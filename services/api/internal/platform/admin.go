package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"porchloaf/api/internal/compliance"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func activePack(ctx context.Context, db rowQuerier) (compliance.Pack, error) {
	var raw []byte
	e := db.QueryRow(ctx, "SELECT payload FROM rule_packs WHERE jurisdiction='US-TX' AND status='published' AND effective_from<=current_date ORDER BY effective_from DESC,created DESC LIMIT 1").Scan(&raw)
	if errors.Is(e, pgx.ErrNoRows) {
		return compliance.DefaultPack(), nil
	}
	if e != nil {
		return compliance.Pack{}, e
	}
	var p compliance.Pack
	e = json.Unmarshal(raw, &p)
	return p, e
}
func adminID(ctx context.Context, db *pgxpool.Pool, r *http.Request) string {
	c, e := r.Cookie("porch_session")
	if e != nil {
		return ""
	}
	var uid string
	db.QueryRow(ctx, "SELECT u.id FROM users u JOIN sessions s ON s.user_id=u.id WHERE s.token=$1 AND s.expires>now() AND u.role='admin'", hash(c.Value)).Scan(&uid)
	return uid
}
func validatePack(p compliance.Pack) error {
	if p.Version == "" || len(p.Version) > 80 || p.Jurisdiction != "US-TX" {
		return fmt.Errorf("Invalid jurisdiction or version")
	}
	if _, e := time.Parse("2006-01-02", p.EffectiveFrom); e != nil || p.EffectiveFrom < "2025-09-01" {
		return fmt.Errorf("Invalid effective date")
	}
	if _, e := time.Parse("2006-01-02", p.LastVerified); e != nil {
		return fmt.Errorf("Invalid review date")
	}
	required := map[string]bool{"training": false, "excluded_foods_absent": false, "non_tcs_bakery": false, "disclosures": false, "allergens_reviewed": false}
	ids := map[string]bool{}
	for _, r := range p.Rules {
		if _, ok := required[r.Condition]; !ok || required[r.Condition] || r.ID == "" || ids[r.ID] || r.Citation == "" || !strings.HasPrefix(r.Source, "https://") || (r.Severity != "action_required" && r.Severity != "review_required") {
			return fmt.Errorf("Invalid or duplicate rule")
		}
		required[r.Condition] = true
		ids[r.ID] = true
	}
	for _, v := range required {
		if !v {
			return fmt.Errorf("All supported checks are required")
		}
	}
	return nil
}
func adminRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/admin/rules", func(w http.ResponseWriter, r *http.Request) {
		if adminID(r.Context(), db, r) == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		pack, e := activePack(r.Context(), db)
		if e != nil {
			fail(w, 500, "Rule pack unavailable")
			return
		}
		rows, e := db.Query(r.Context(), "SELECT version,status,payload FROM rule_packs ORDER BY created DESC")
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var v, s string
			var p json.RawMessage
			if rows.Scan(&v, &s, &p) == nil {
				list = append(list, map[string]any{"version": v, "status": s, "pack": p})
			}
		}
		reply(w, 200, map[string]any{"active": pack, "versions": list})
	})
	m.HandleFunc("POST /api/v1/admin/rules", func(w http.ResponseWriter, r *http.Request) {
		uid := adminID(r.Context(), db, r)
		if uid == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		var p compliance.Pack
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&p) != nil {
			fail(w, 400, "Invalid pack")
			return
		}
		if e := validatePack(p); e != nil {
			fail(w, 400, e.Error())
			return
		}
		raw, _ := json.Marshal(p)
		if _, e := db.Exec(r.Context(), "INSERT INTO rule_packs(version,jurisdiction,effective_from,payload,status) VALUES($1,$2,$3,$4,'draft')", p.Version, p.Jurisdiction, p.EffectiveFrom, raw); e != nil {
			fail(w, 409, "Version already exists or is invalid")
			return
		}
		reply(w, 201, map[string]string{"status": "draft"})
	})
	m.HandleFunc("POST /api/v1/admin/rules/{version}/publish", func(w http.ResponseWriter, r *http.Request) {
		uid := adminID(r.Context(), db, r)
		if uid == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		var q struct{ SourcesReviewed bool }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&q) != nil || !q.SourcesReviewed {
			fail(w, 400, "Source review confirmation required")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var raw []byte
		if tx.QueryRow(ctx, "SELECT payload FROM rule_packs WHERE version=$1 AND status='draft' FOR UPDATE", r.PathValue("version")).Scan(&raw) != nil {
			fail(w, 404, "Draft not found")
			return
		}
		var p compliance.Pack
		if json.Unmarshal(raw, &p) != nil || validatePack(p) != nil {
			fail(w, 400, "Invalid pack")
			return
		}
		if _, e = tx.Exec(ctx, "UPDATE rule_packs SET status='published',reviewed_by=$1 WHERE version=$2", uid, p.Version); e == nil {
			_, e = tx.Exec(ctx, "INSERT INTO audit_events(id,user_id,action,resource) VALUES($1,$2,'rules.published',$3)", id(), uid, p.Version)
		}
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Publication failed")
			return
		}
		reply(w, 200, map[string]string{"status": "published"})
	})
	m.HandleFunc("POST /api/v1/admin/rules/simulate", func(w http.ResponseWriter, r *http.Request) {
		if adminID(r.Context(), db, r) == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		var q struct {
			Pack     compliance.Pack
			Evidence compliance.Evidence
			Date     string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&q) != nil || validatePack(q.Pack) != nil {
			fail(w, 400, "Invalid simulation")
			return
		}
		at, e := time.Parse("2006-01-02", q.Date)
		if e != nil {
			fail(w, 400, "Invalid date")
			return
		}
		reply(w, 200, compliance.EvaluatePack(q.Pack, q.Evidence, at))
	})
	m.HandleFunc("GET /api/v1/admin/audit", func(w http.ResponseWriter, r *http.Request) {
		if adminID(r.Context(), db, r) == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		rows, e := db.Query(r.Context(), "SELECT action,resource,created FROM audit_events ORDER BY created DESC LIMIT 200")
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var a, b string
			var t time.Time
			if rows.Scan(&a, &b, &t) == nil {
				out = append(out, map[string]any{"action": a, "resource": b, "created": t})
			}
		}
		reply(w, 200, out)
	})
}
