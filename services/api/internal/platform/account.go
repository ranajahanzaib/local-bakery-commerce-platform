package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func customerID(ctx context.Context, db *pgxpool.Pool, r *http.Request) string {
	c, e := r.Cookie("porch_session")
	if e != nil {
		return ""
	}
	var uid string
	db.QueryRow(ctx, "SELECT u.id FROM users u JOIN sessions s ON s.user_id=u.id WHERE s.token=$1 AND s.expires>now() AND u.role='customer'", hash(c.Value)).Scan(&uid)
	return uid
}
func accountRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("POST /api/v1/customer-register", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Email, Password string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || !strings.Contains(q.Email, "@") || len(q.Password) < 12 || len(q.Password) > 72 {
			fail(w, 400, "Invalid account details")
			return
		}
		pw, e := bcrypt.GenerateFromPassword([]byte(q.Password), bcrypt.DefaultCost)
		if e != nil {
			fail(w, 400, "Invalid password")
			return
		}
		if _, e = db.Exec(r.Context(), "INSERT INTO users VALUES($1,$2,$3,'customer')", id(), strings.ToLower(strings.TrimSpace(q.Email)), string(pw)); e != nil {
			fail(w, 409, "Account unavailable")
			return
		}
		reply(w, 201, map[string]string{"status": "created"})
	})
	m.HandleFunc("GET /api/v1/account", func(w http.ResponseWriter, r *http.Request) {
		uid := customerID(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT o.id,b.name,o.status,o.total,w.starts FROM orders o JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id JOIN windows w ON w.id=o.window_id WHERE o.customer_user_id=$1 ORDER BY o.created DESC`, uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		orders := []map[string]any{}
		for rows.Next() {
			var id, b, s string
			var total int64
			var pickup any
			if rows.Scan(&id, &b, &s, &total, &pickup) == nil {
				orders = append(orders, map[string]any{"id": id, "bakery": b, "status": s, "total": total, "pickup": pickup})
			}
		}
		reply(w, 200, map[string]any{"orders": orders})
	})
	m.HandleFunc("GET /api/v1/favorites", func(w http.ResponseWriter, r *http.Request) {
		uid := customerID(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), "SELECT bakery_id FROM favorites WHERE user_id=$1", uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		list := []string{}
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				list = append(list, id)
			}
		}
		reply(w, 200, list)
	})
	m.HandleFunc("POST /api/v1/favorites/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := customerID(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct{ Remove bool }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&q) != nil {
			fail(w, 400, "Invalid request")
			return
		}
		var e error
		if q.Remove {
			_, e = db.Exec(r.Context(), "DELETE FROM favorites WHERE user_id=$1 AND bakery_id=$2", uid, r.PathValue("id"))
		} else {
			_, e = db.Exec(r.Context(), "INSERT INTO favorites VALUES($1,$2) ON CONFLICT DO NOTHING", uid, r.PathValue("id"))
		}
		if e != nil {
			fail(w, 404, "Bakery unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": "updated"})
	})
	m.HandleFunc("POST /api/v1/reviews/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := customerID(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct {
			Rating int
			Body   string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || q.Rating < 1 || q.Rating > 5 || len(q.Body) > 1000 {
			fail(w, 400, "Invalid review")
			return
		}
		tag, e := db.Exec(r.Context(), `INSERT INTO reviews(id,order_id,bakery_id,rating,body) SELECT $1,o.id,d.bakery_id,$2,$3 FROM orders o JOIN drops d ON d.id=o.drop_id WHERE o.id=$4 AND o.customer_user_id=$5 AND o.status='collected' ON CONFLICT DO NOTHING`, id(), q.Rating, q.Body, r.PathValue("id"), uid)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409, "Review requires a collected order")
			return
		}
		reply(w, 201, map[string]string{"status": "recorded"})
	})
}

func privacyRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/account/export", func(w http.ResponseWriter, r *http.Request) {
		uid := customerID(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Customer sign in required")
			return
		}
		var email string
		if db.QueryRow(r.Context(), "SELECT email FROM users WHERE id=$1", uid).Scan(&email) != nil {
			fail(w, 404, "Account unavailable")
			return
		}
		rows, e := db.Query(r.Context(), "SELECT id,drop_id,status,total,created FROM orders WHERE customer_user_id=$1 ORDER BY created", uid)
		if e != nil {
			fail(w, 500, "Export failed")
			return
		}
		defer rows.Close()
		orders := []map[string]any{}
		for rows.Next() {
			var id, d, s string
			var total int64
			var created any
			if rows.Scan(&id, &d, &s, &total, &created) == nil {
				orders = append(orders, map[string]any{"id": id, "dropId": d, "status": s, "total": total, "created": created})
			}
		}
		reply(w, 200, map[string]any{"email": email, "orders": orders})
	})
	m.HandleFunc("POST /api/v1/account/delete", func(w http.ResponseWriter, r *http.Request) {
		uid := customerID(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Customer sign in required")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var active int
		if tx.QueryRow(ctx, "SELECT count(*) FROM orders WHERE customer_user_id=$1 AND status IN ('reserved','confirmed') AND (status='confirmed' OR expires>now())", uid).Scan(&active) != nil || active > 0 {
			fail(w, 409, "Complete or cancel active orders first")
			return
		}
		for _, q := range []string{"DELETE FROM sessions WHERE user_id=$1", "DELETE FROM favorites WHERE user_id=$1", "UPDATE users SET email='deleted-'||id||'@invalid.local',password='disabled',role='deleted' WHERE id=$1"} {
			if _, e = tx.Exec(ctx, q, uid); e != nil {
				fail(w, 500, "Deletion failed")
				return
			}
		}
		if tx.Commit(ctx) != nil {
			fail(w, 500, "Commit failed")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "porch_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		reply(w, 200, map[string]string{"status": "deleted"})
	})
}
