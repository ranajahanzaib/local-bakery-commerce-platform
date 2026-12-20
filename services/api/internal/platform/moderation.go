package platform

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func moderationRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/admin/bakeries", func(w http.ResponseWriter, r *http.Request) {
		if adminID(r.Context(), db, r) == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		rows, e := db.Query(r.Context(), "SELECT id,name,city,suspended FROM bakeries ORDER BY name")
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var id, n, c string
			var s bool
			if rows.Scan(&id, &n, &c, &s) == nil {
				out = append(out, map[string]any{"id": id, "name": n, "city": c, "suspended": s})
			}
		}
		reply(w, 200, out)
	})
	m.HandleFunc("POST /api/v1/admin/bakeries/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := adminID(r.Context(), db, r)
		if uid == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		var q struct {
			Suspended bool
			Reason    string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || q.Reason == "" {
			fail(w, 400, "Moderation reason required")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		tag, e := tx.Exec(ctx, "UPDATE bakeries SET suspended=$1 WHERE id=$2", q.Suspended, r.PathValue("id"))
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 404, "Bakery not found")
			return
		}
		action := "bakery.restored"
		if q.Suspended {
			action = "bakery.suspended"
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_events(id,user_id,action,resource) VALUES($1,$2,$3,$4)", id(), uid, action, r.PathValue("id")+": "+q.Reason); e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Moderation failed")
			return
		}
		reply(w, 200, map[string]bool{"suspended": q.Suspended})
	})
	m.HandleFunc("GET /api/v1/admin/reports", func(w http.ResponseWriter, r *http.Request) {
		if adminID(r.Context(), db, r) == "" {
			fail(w, 403, "Administrator access required")
			return
		}
		var bakeries, orders, review int64
		if db.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM bakeries),(SELECT count(*) FROM orders WHERE status IN ('confirmed','collected')),(SELECT count(*) FROM compliance_assessments WHERE status<>'requirements_met')`).Scan(&bakeries, &orders, &review) != nil {
			fail(w, 500, "Query failed")
			return
		}
		reply(w, 200, map[string]int64{"bakeries": bakeries, "orders": orders, "assessmentsRequiringReview": review})
	})
	m.HandleFunc("PATCH /api/v1/bakeries/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct {
			Name, Description, City, Zip, Timezone string
			Training                               bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil || q.Name == "" || q.Description == "" || q.City == "" {
			fail(w, 400, "Invalid settings")
			return
		}
		if _, e := time.LoadLocation(q.Timezone); e != nil {
			fail(w, 400, "Invalid timezone")
			return
		}
		tag, e := db.Exec(r.Context(), "UPDATE bakeries SET name=$1,description=$2,city=$3,public_zip=$4,timezone=$5,training=$6 WHERE id=$7 AND owner_id=$8", q.Name, q.Description, q.City, q.Zip, q.Timezone, q.Training, r.PathValue("id"), uid)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 404, "Bakery unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": "updated"})
	})
}
