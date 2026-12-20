package platform

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type cartLine struct {
	ProductID string
	Quantity  int
}

func reservationRoute(m *http.ServeMux, db *pgxpool.Pool, demo bool) {
	m.HandleFunc("POST /api/v1/reservations", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			DropID, ProductID, WindowID, Email, Customer, Key string
			Quantity                                          int
			Items                                             []cartLine
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&q) != nil || !strings.Contains(q.Email, "@") || q.Customer == "" || len(q.Key) < 16 {
			fail(w, 400, "Invalid reservation details")
			return
		}
		if len(q.Items) == 0 {
			q.Items = []cartLine{{q.ProductID, q.Quantity}}
		}
		if len(q.Items) > 20 {
			fail(w, 400, "Too many products")
			return
		}
		seen := map[string]bool{}
		quantity := 0
		for _, line := range q.Items {
			if line.ProductID == "" || line.Quantity < 1 || line.Quantity > 100 || seen[line.ProductID] {
				fail(w, 400, "Invalid cart")
				return
			}
			seen[line.ProductID] = true
			quantity += line.Quantity
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var cap int
		var open, cut time.Time
		var state string
		if tx.QueryRow(ctx, "SELECT capacity,opens,cutoff,state FROM drops WHERE id=$1 FOR UPDATE", q.DropID).Scan(&cap, &open, &cut, &state) != nil {
			fail(w, 404, "Drop not found")
			return
		}
		var existing, window, email string
		if tx.QueryRow(ctx, "SELECT id,window_id,email FROM orders WHERE request_key=$1 AND drop_id=$2", q.Key, q.DropID).Scan(&existing, &window, &email) == nil {
			if window != q.WindowID || email != q.Email {
				fail(w, 409, "Idempotency key reused")
				return
			}
			rows, err := tx.Query(ctx, "SELECT product_id,quantity FROM order_items WHERE order_id=$1", existing)
			if err != nil {
				fail(w, 500, "Query failed")
				return
			}
			prior := map[string]int{}
			for rows.Next() {
				var p string
				var n int
				if rows.Scan(&p, &n) == nil {
					prior[p] = n
				}
			}
			rows.Close()
			if len(prior) != len(q.Items) {
				fail(w, 409, "Idempotency key reused")
				return
			}
			for _, l := range q.Items {
				if prior[l.ProductID] != l.Quantity {
					fail(w, 409, "Idempotency key reused")
					return
				}
			}
			token := id()
			if _, err = tx.Exec(ctx, "INSERT INTO order_access VALUES($1,$2,now()+interval '30 days')", hash(token), existing); err != nil || tx.Commit(ctx) != nil {
				fail(w, 500, "Token creation failed")
				return
			}
			reply(w, 200, map[string]string{"id": existing, "token": token})
			return
		}
		if state != "published" || time.Now().Before(open) || !time.Now().Before(cut) {
			fail(w, 409, "Preorders are closed")
			return
		}
		var windowCap, windowUsed, used int
		if tx.QueryRow(ctx, "SELECT capacity FROM windows WHERE id=$1 AND drop_id=$2", q.WindowID, q.DropID).Scan(&windowCap) != nil {
			fail(w, 400, "Invalid pickup window")
			return
		}
		if tx.QueryRow(ctx, `SELECT coalesce(sum(units),0),coalesce(sum(quantity) FILTER(WHERE window_id=$2),0) FROM orders WHERE drop_id=$1 AND (status IN ('confirmed','collected') OR (status='reserved' AND expires>now()))`, q.DropID, q.WindowID).Scan(&used, &windowUsed) != nil {
			fail(w, 500, "Capacity query failed")
			return
		}
		if windowUsed+quantity > windowCap {
			fail(w, 409, "Pickup window full")
			return
		}
		type item struct {
			product  string
			qty      int
			snapshot []byte
		}
		var items []item
		var total int64
		units := 0
		for _, line := range q.Items {
			var price int64
			var unit, limit, count int
			var snapshot []byte
			if tx.QueryRow(ctx, `SELECT p.price,p.capacity,dp.limit_qty,to_jsonb(p)||jsonb_build_object('label_evidence',(SELECT evidence FROM compliance_assessments WHERE product_id=p.id ORDER BY created DESC,id DESC LIMIT 1)) FROM products p JOIN drop_products dp ON dp.product_id=p.id JOIN drops d ON d.id=dp.drop_id AND d.bakery_id=p.bakery_id WHERE dp.drop_id=$1 AND p.id=$2 AND p.reviewed AND NOT EXISTS(SELECT 1 FROM bakeries b WHERE b.id=p.bakery_id AND (b.suspended OR NOT b.training))`, q.DropID, line.ProductID).Scan(&price, &unit, &limit, &snapshot) != nil {
				fail(w, 400, "Product unavailable")
				return
			}
			if !demo {
				var status, version string
				pack, err := activePack(ctx, tx)
				if err != nil {
					fail(w, 503, "Rule pack unavailable")
					return
				}
				if tx.QueryRow(ctx, "SELECT status,pack_version FROM compliance_assessments WHERE product_id=$1 ORDER BY created DESC,id DESC LIMIT 1", line.ProductID).Scan(&status, &version) != nil || status != "requirements_met" || version != pack.Version {
					fail(w, 409, "Product assessment required")
					return
				}
			}
			if tx.QueryRow(ctx, `SELECT coalesce(sum(i.quantity),0) FROM order_items i JOIN orders o ON o.id=i.order_id WHERE o.drop_id=$1 AND i.product_id=$2 AND (o.status IN ('confirmed','collected') OR (o.status='reserved' AND o.expires>now()))`, q.DropID, line.ProductID).Scan(&count) != nil {
				fail(w, 500, "Capacity query failed")
				return
			}
			if count+line.Quantity > limit || price < 0 || price > 100000000 || unit > 100000 {
				fail(w, 409, "Product limit exceeded")
				return
			}
			units += unit * line.Quantity
			total += price * int64(line.Quantity)
			items = append(items, item{line.ProductID, line.Quantity, snapshot})
		}
		if used+units > cap {
			fail(w, 409, "Production capacity unavailable")
			return
		}
		oid := id()
		holdMinutes := 10
		if !demo {
			holdMinutes = 40
		}
		_, e = tx.Exec(ctx, "INSERT INTO orders(id,drop_id,window_id,email,customer,request_key,status,quantity,units,total,expires) VALUES($1,$2,$3,$4,$5,$6,'reserved',$7,$8,$9,now()+($10 * interval '1 minute'))", oid, q.DropID, q.WindowID, q.Email, q.Customer, q.Key, quantity, units, total, holdMinutes)
		if cookie, err := r.Cookie("porch_session"); err == nil && e == nil {
			_, e = tx.Exec(ctx, `UPDATE orders SET customer_user_id=u.id FROM sessions s JOIN users u ON u.id=s.user_id WHERE orders.id=$1 AND s.token=$2 AND s.expires>now() AND u.role='customer' AND u.email=$3`, oid, hash(cookie.Value), strings.ToLower(q.Email))
		}
		for _, l := range items {
			if e != nil {
				break
			}
			_, e = tx.Exec(ctx, "INSERT INTO order_items VALUES($1,$2,$3,$4)", oid, l.product, l.snapshot, l.qty)
		}
		token := id()
		if e == nil {
			_, e = tx.Exec(ctx, "INSERT INTO order_access VALUES($1,$2,now()+interval '30 days')", hash(token), oid)
		}
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 409, "Reservation could not be created")
			return
		}
		reply(w, 201, map[string]string{"id": oid, "token": token})
	})
}
