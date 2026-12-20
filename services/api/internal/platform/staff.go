package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func operationsUser(ctx context.Context, db *pgxpool.Pool, r *http.Request) string {
	c, e := r.Cookie("porch_session")
	if e != nil {
		return ""
	}
	var uid string
	db.QueryRow(ctx, "SELECT u.id FROM users u JOIN sessions s ON s.user_id=u.id WHERE s.token=$1 AND s.expires>now() AND u.role IN ('baker','staff')", hash(c.Value)).Scan(&uid)
	return uid
}

const operationsAccess = `(b.owner_id=$1 OR EXISTS(SELECT 1 FROM bakery_memberships m WHERE m.bakery_id=b.id AND m.user_id=$1 AND m.role='staff'))`

func staffRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("POST /api/v1/bakeries/{id}/staff", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct{ Email, Password string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || !strings.Contains(q.Email, "@") || len(q.Password) < 12 || len(q.Password) > 72 {
			fail(w, 400, "Email and password required")
			return
		}
		pw, e := bcrypt.GenerateFromPassword([]byte(q.Password), bcrypt.DefaultCost)
		if e != nil {
			fail(w, 400, "Invalid password")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var b string
		if tx.QueryRow(ctx, "SELECT id FROM bakeries WHERE id=$1 AND owner_id=$2", r.PathValue("id"), uid).Scan(&b) != nil {
			fail(w, 404, "Bakery not found")
			return
		}
		email := strings.ToLower(strings.TrimSpace(q.Email))
		_, e = tx.Exec(ctx, "INSERT INTO users VALUES($1,$2,$3,'staff') ON CONFLICT(email) DO NOTHING", id(), email, string(pw))
		if e != nil {
			fail(w, 500, "Account creation failed")
			return
		}
		tag, e := tx.Exec(ctx, "INSERT INTO bakery_memberships SELECT $1,id,'staff' FROM users WHERE email=$2 AND role='staff' ON CONFLICT DO NOTHING", b, email)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409, "Staff account already assigned or unavailable")
			return
		}
		if tx.Commit(ctx) != nil {
			fail(w, 500, "Commit failed")
			return
		}
		reply(w, 201, map[string]string{"status": "assigned"})
	})
	m.HandleFunc("GET /api/v1/staff/drops", func(w http.ResponseWriter, r *http.Request) {
		uid := operationsUser(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT d.id,d.name,b.name FROM drops d JOIN bakeries b ON b.id=d.bakery_id WHERE `+operationsAccess+" AND d.bake_at>now()-interval '1 day' ORDER BY d.bake_at", uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]string{}
		for rows.Next() {
			var id, n, b string
			if rows.Scan(&id, &n, &b) == nil {
				out = append(out, map[string]string{"id": id, "name": n, "bakery": b})
			}
		}
		reply(w, 200, out)
	})
}
