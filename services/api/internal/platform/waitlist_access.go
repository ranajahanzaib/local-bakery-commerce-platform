package platform

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func waitlistAccess(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/waitlist/{id}", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if len(token) != 32 {
			fail(w, 401, "Access required")
			return
		}
		var status, name string
		var qty int
		if db.QueryRow(r.Context(), "SELECT w.status,p.name,w.quantity FROM waitlist w JOIN products p ON p.id=w.product_id WHERE w.id=$1 AND w.token_hash=$2", r.PathValue("id"), hash(token)).Scan(&status, &name, &qty) != nil {
			fail(w, 404, "Entry unavailable")
			return
		}
		reply(w, 200, map[string]any{"status": status, "product": name, "quantity": qty})
	})
	m.HandleFunc("POST /api/v1/waitlist/{id}/withdraw", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if len(token) != 32 {
			fail(w, 401, "Access required")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var drop, status string
		if tx.QueryRow(ctx, "SELECT drop_id,status FROM waitlist WHERE id=$1 AND token_hash=$2", r.PathValue("id"), hash(token)).Scan(&drop, &status) != nil {
			fail(w, 404, "Entry unavailable")
			return
		}
		if _, e = tx.Exec(ctx, "SELECT id FROM drops WHERE id=$1 FOR UPDATE", drop); e != nil {
			fail(w, 500, "Lock failed")
			return
		}
		if _, e = tx.Exec(ctx, "UPDATE waitlist SET status='withdrawn' WHERE id=$1 AND status IN ('waiting','offered')", r.PathValue("id")); e != nil {
			fail(w, 500, "Withdrawal failed")
			return
		}
		if _, e = tx.Exec(ctx, "UPDATE orders SET status='cancelled' WHERE request_key=$1 AND status='reserved'", "offer-"+r.PathValue("id")); e != nil {
			fail(w, 500, "Withdrawal failed")
			return
		}
		if tx.Commit(ctx) != nil {
			fail(w, 500, "Commit failed")
			return
		}
		reply(w, 200, map[string]string{"status": "withdrawn"})
	})
}
