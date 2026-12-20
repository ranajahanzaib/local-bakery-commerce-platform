package platform

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func publicURL() string {
	if s := os.Getenv("PUBLIC_URL"); s != "" {
		return strings.TrimRight(s, "/")
	}
	return "http://localhost:3000"
}
func customerRoutes(m *http.ServeMux, db *pgxpool.Pool, demo bool) {
	m.HandleFunc("GET /api/v1/orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		uid := customerID(r.Context(), db, r)
		if len(token) != 32 && uid == "" {
			fail(w, 401, "Order access required")
			return
		}
		var name, status, bakery string
		var total int64
		var qty int
		var starts, cut time.Time
		e := db.QueryRow(r.Context(), `SELECT o.customer,o.status,b.name,o.total,o.quantity,w.starts,d.cutoff FROM orders o LEFT JOIN order_access a ON a.order_id=o.id JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id JOIN windows w ON w.id=o.window_id WHERE o.id=$1 AND ((a.token_hash=$2 AND a.expires>now()) OR (o.customer_user_id=$3 AND $3<>''))`, r.PathValue("id"), hash(token), uid).Scan(&name, &status, &bakery, &total, &qty, &starts, &cut)
		if e != nil {
			fail(w, 404, "Order access expired or unavailable")
			return
		}
		reply(w, 200, map[string]any{"customer": name, "status": status, "bakery": bakery, "total": total, "quantity": qty, "pickup": starts, "canCancel": status == "confirmed" && time.Now().Before(cut)})
	})
	m.HandleFunc("POST /api/v1/orders/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {

		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		uid := customerID(r.Context(), db, r)
		if len(token) != 32 && uid == "" {
			fail(w, 401, "Order access required")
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
		if tx.QueryRow(ctx, `SELECT o.drop_id FROM orders o LEFT JOIN order_access a ON a.order_id=o.id WHERE o.id=$1 AND ((a.token_hash=$2 AND a.expires>now()) OR (o.customer_user_id=$3 AND $3<>''))`, r.PathValue("id"), hash(token), uid).Scan(&drop) != nil {
			fail(w, 404, "Order unavailable")
			return
		}
		if _, e = tx.Exec(ctx, "SELECT id FROM drops WHERE id=$1 FOR UPDATE", drop); e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		var email string
		if tx.QueryRow(ctx, `UPDATE orders SET status='cancelled' WHERE id=$1 AND status='confirmed' AND EXISTS(SELECT 1 FROM drops WHERE id=$2 AND cutoff>now()) RETURNING email`, r.PathValue("id"), drop).Scan(&email) != nil {
			fail(w, 409, "Cancellation deadline passed or order unavailable")
			return
		}
		if !demo {
			var intent string
			if tx.QueryRow(ctx, "SELECT intent_id FROM payments WHERE order_id=$1 AND status='paid'", r.PathValue("id")).Scan(&intent) != nil {
				fail(w, 409, "Payment is not available for refund")
				return
			}
			if _, e = tx.Exec(ctx, "INSERT INTO refunds(order_id,intent_id) VALUES($1,$2) ON CONFLICT DO NOTHING", r.PathValue("id"), intent); e != nil {
				fail(w, 500, "Refund queue failed")
				return
			}
		}
		_, e = tx.Exec(ctx, "INSERT INTO notifications(id,recipient,subject,body,created) VALUES($1,$2,'Order cancelled',$3,now())", id(), email, "Your order has been cancelled. Any applicable refund will be processed.")
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Cancellation failed")
			return
		}
		reply(w, 200, map[string]string{"status": "cancelled"})
	})
}
