package platform

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func cancelDropRoute(m *http.ServeMux, db *pgxpool.Pool, demo bool) {
	m.HandleFunc("POST /api/v1/bake-drops/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var drop string
		if tx.QueryRow(ctx, `SELECT d.id FROM drops d JOIN bakeries b ON b.id=d.bakery_id WHERE d.id=$1 AND b.owner_id=$2 AND d.state='published' AND d.bake_at>now() FOR UPDATE OF d`, r.PathValue("id"), uid).Scan(&drop) != nil {
			fail(w, 409, "Drop cannot be cancelled")
			return
		}
		if !demo {
			if _, e = tx.Exec(ctx, `INSERT INTO refunds(order_id,intent_id) SELECT o.id,p.intent_id FROM orders o JOIN payments p ON p.order_id=o.id WHERE o.drop_id=$1 AND o.status='confirmed' AND p.status='paid' AND p.intent_id IS NOT NULL ON CONFLICT DO NOTHING`, drop); e != nil {
				fail(w, 500, "Refund queue failed")
				return
			}
		}
		if _, e = tx.Exec(ctx, `INSERT INTO notifications(id,recipient,subject,body,created) SELECT 'drop-cancel-'||o.id,o.email,'Bake cancelled','Your bake drop has been cancelled. Any applicable refund will be processed.',now() FROM orders o WHERE o.drop_id=$1 AND o.status IN ('confirmed','reserved') ON CONFLICT DO NOTHING`, drop); e != nil {
			fail(w, 500, "Notification failed")
			return
		}
		if _, e = tx.Exec(ctx, "UPDATE orders SET status='cancelled' WHERE drop_id=$1 AND status IN ('confirmed','reserved')", drop); e != nil {
			fail(w, 500, "Order update failed")
			return
		}
		if _, e = tx.Exec(ctx, "UPDATE drops SET state='cancelled' WHERE id=$1", drop); e != nil {
			fail(w, 500, "Drop update failed")
			return
		}
		if tx.Commit(ctx) != nil {
			fail(w, 500, "Commit failed")
			return
		}
		reply(w, 200, map[string]string{"status": "cancelled"})
	})
}
