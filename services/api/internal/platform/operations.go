package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"porchloaf/api/internal/compliance"
	"porchloaf/api/internal/integrations"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const texasDisclosure = "THIS PRODUCT WAS PRODUCED IN A PRIVATE RESIDENCE THAT IS NOT SUBJECT TO GOVERNMENTAL LICENSING OR INSPECTION."

func operations(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/pickups/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := operationsUser(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT o.id,o.customer,o.quantity,o.status,o.fulfillment,w.starts FROM orders o JOIN windows w ON w.id=o.window_id JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id WHERE d.id=$1 AND (b.owner_id=$2 OR EXISTS(SELECT 1 FROM bakery_memberships m WHERE m.bakery_id=b.id AND m.user_id=$2 AND m.role='staff')) AND o.status IN ('confirmed','collected') ORDER BY w.starts,o.customer`, r.PathValue("id"), uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var id, n, status, fulfillment string
			var q int
			var t time.Time
			if rows.Scan(&id, &n, &q, &status, &fulfillment, &t) == nil {
				out = append(out, map[string]any{"id": id, "customer": n, "quantity": q, "status": status, "fulfillment": fulfillment, "starts": t})
			}
		}
		reply(w, 200, out)
	})
	m.HandleFunc("POST /api/v1/pickups/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := operationsUser(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct{ Undo bool }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&q) != nil {
			fail(w, 400, "Invalid request")
			return
		}
		from, to := "confirmed", "collected"
		if q.Undo {
			from, to = to, from
		}
		tag, e := db.Exec(r.Context(), `UPDATE orders o SET status=$1,fulfillment=CASE WHEN $1='collected' THEN 'collected' ELSE 'ready' END FROM drops d JOIN bakeries b ON b.id=d.bakery_id WHERE o.id=$2 AND o.drop_id=d.id AND (b.owner_id=$3 OR EXISTS(SELECT 1 FROM bakery_memberships m WHERE m.bakery_id=b.id AND m.user_id=$3 AND m.role='staff')) AND o.status=$4 AND ($1='confirmed' OR o.fulfillment='ready')`, to, r.PathValue("id"), uid, from)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409, "Order unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": to})
	})
	m.HandleFunc("PATCH /api/v1/pickups/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := operationsUser(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct{ State string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&q) != nil {
			fail(w, 400, "Invalid state")
			return
		}
		allowed := map[string]string{"preparing": "pending", "ready": "preparing", "no_show": "ready", "ready_from_no_show": "no_show"}
		from, ok := allowed[q.State]
		if !ok {
			fail(w, 400, "Invalid transition")
			return
		}
		to := q.State
		if to == "ready_from_no_show" {
			to = "ready"
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		tag, e := tx.Exec(ctx, `UPDATE orders o SET fulfillment=$1 FROM drops d JOIN bakeries b ON b.id=d.bakery_id WHERE o.id=$2 AND o.drop_id=d.id AND o.status='confirmed' AND o.fulfillment=$4 AND (b.owner_id=$3 OR EXISTS(SELECT 1 FROM bakery_memberships m WHERE m.bakery_id=b.id AND m.user_id=$3 AND m.role='staff'))`, to, r.PathValue("id"), uid, from)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409, "Transition unavailable")
			return
		}
		if to == "ready" {
			if _, e = tx.Exec(ctx, "INSERT INTO notifications(id,recipient,subject,body,created) SELECT $1,email,'Order ready','Your preorder is ready for pickup.',now() FROM orders WHERE id=$2", id(), r.PathValue("id")); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		}
		if tx.Commit(ctx) != nil {
			fail(w, 500, "Commit failed")
			return
		}
		reply(w, 200, map[string]string{"fulfillment": to})
	})
	m.HandleFunc("GET /api/v1/production/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := operationsUser(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT i.snapshot->>'name',i.snapshot->>'ingredients',i.snapshot->>'allergens',sum(i.quantity) FROM order_items i JOIN orders o ON o.id=i.order_id JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id WHERE d.id=$1 AND (b.owner_id=$2 OR EXISTS(SELECT 1 FROM bakery_memberships m WHERE m.bakery_id=b.id AND m.user_id=$2 AND m.role='staff')) AND o.status IN ('confirmed','collected') GROUP BY 1,2,3`, r.PathValue("id"), uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var n, i, a string
			var q int64
			if rows.Scan(&n, &i, &a, &q) == nil {
				out = append(out, map[string]any{"name": n, "ingredients": i, "allergens": a, "quantity": q})
			}
		}
		reply(w, 200, out)
	})
	m.HandleFunc("GET /api/v1/labels/{id}/print.pdf", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var l integrations.Label
		var raw []byte
		err := db.QueryRow(r.Context(), `SELECT b.name,p.name,p.ingredients,p.allergens,a.evidence FROM products p JOIN bakeries b ON b.id=p.bakery_id JOIN LATERAL (SELECT evidence,status FROM compliance_assessments WHERE product_id=p.id ORDER BY created DESC,id DESC LIMIT 1) a ON true WHERE p.id=$1 AND b.owner_id=$2 AND p.reviewed AND a.status='requirements_met'`, r.PathValue("id"), uid).Scan(&l.Bakery, &l.Product, &l.Ingredients, &l.Allergens, &raw)
		if err != nil {
			fail(w, 409, "A successful product assessment is required")
			return
		}
		var evidence compliance.Evidence
		if json.Unmarshal(raw, &evidence) != nil {
			fail(w, 500, "Invalid evidence")
			return
		}
		l.Registration = evidence.RegistrationID
		l.WeightGrams = evidence.NetWeightGrams
		l.Disclosure = texasDisclosure
		size := r.URL.Query().Get("size")
		if size == "" {
			size = "letter"
		}
		data, e := integrations.LabelPDF(l, size)
		if e != nil {
			fail(w, 422, e.Error())
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=product-label.pdf")
		w.Write(data)
	})
	m.HandleFunc("GET /api/v1/labels/{id}/draft.pdf", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var label integrations.DraftLabel
		if db.QueryRow(r.Context(), "SELECT b.name,p.name,p.ingredients,p.allergens FROM products p JOIN bakeries b ON b.id=p.bakery_id WHERE p.id=$1 AND b.owner_id=$2", r.PathValue("id"), uid).Scan(&label.Bakery, &label.Product, &label.Ingredients, &label.Allergens) != nil {
			fail(w, 404, "Product not found")
			return
		}
		label.Disclosure = texasDisclosure
		data, e := integrations.DraftLabelPDF(label)
		if e != nil {
			fail(w, 500, "PDF generation failed")
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=label-draft.pdf")
		w.Write(data)
	})
	m.HandleFunc("GET /api/v1/labels/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var bakery, n, i, a string
		var reviewed bool
		if db.QueryRow(r.Context(), "SELECT b.name,p.name,p.ingredients,p.allergens,p.reviewed FROM products p JOIN bakeries b ON b.id=p.bakery_id WHERE p.id=$1 AND b.owner_id=$2", r.PathValue("id"), uid).Scan(&bakery, &n, &i, &a, &reviewed) != nil {
			fail(w, 404, "Product not found")
			return
		}
		if !reviewed || i == "" || a == "" {
			fail(w, 409, "Ingredient review required")
			return
		}
		reply(w, 200, map[string]string{"bakery": bakery, "product": n, "ingredients": i, "allergens": a, "disclosure": texasDisclosure, "status": "Draft: address or registration identifier and net quantity require verification"})
	})
	m.HandleFunc("POST /api/v1/waitlist", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			DropID, ProductID, Email string
			Quantity                 int
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || q.Quantity < 1 || q.Quantity > 100 || !strings.Contains(q.Email, "@") {
			fail(w, 400, "Invalid waitlist request")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		wid, token := id(), id()
		tag, e := tx.Exec(ctx, `INSERT INTO waitlist(id,drop_id,product_id,email,quantity,token_hash) SELECT $1,d.id,dp.product_id,$4,$5,$6 FROM drops d JOIN drop_products dp ON dp.drop_id=d.id WHERE d.id=$2 AND dp.product_id=$3 AND d.state='published' AND d.cutoff>now()`, wid, q.DropID, q.ProductID, q.Email, q.Quantity, hash(token))
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409, "Waitlist unavailable")
			return
		}
		_, e = tx.Exec(ctx, "INSERT INTO notifications(id,recipient,subject,body,created) VALUES($1,$2,'Waitlist joined',$3,now())", id(), q.Email, "Manage your waitlist entry: "+publicURL()+"/waitlist/"+wid+"#token="+token)
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Waitlist save failed")
			return
		}
		reply(w, 201, map[string]string{"status": "waiting", "id": wid, "token": token})
	})
}

// ProcessWaitlist reserves capacity for eligible requests in arrival order.
func ProcessWaitlist(ctx context.Context, db *pgxpool.Pool) error {
	// Expired offers stop holding capacity and are reported once.
	_, err := db.Exec(ctx, `WITH expired AS (
 UPDATE orders o SET status='expired' FROM waitlist w
 WHERE o.request_key='offer-'||w.id AND w.status='offered'
 AND o.status='reserved' AND o.expires<=now()
 RETURNING w.id,w.email
 ), changed AS (
 UPDATE waitlist w SET status='expired' FROM expired e WHERE w.id=e.id RETURNING w.id,w.email
 ) INSERT INTO notifications(id,recipient,subject,body,created)
 SELECT 'offer-expired-'||id,email,'Waitlist offer expired','Your reservation offer has expired.',now() FROM changed
 ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}

	rows, e := db.Query(ctx, "SELECT DISTINCT drop_id FROM waitlist WHERE status='waiting'")
	if e != nil {
		return e
	}
	var drops []string
	for rows.Next() {
		var d string
		if rows.Scan(&d) == nil {
			drops = append(drops, d)
		}
	}
	rows.Close()
	for _, d := range drops {
		tx, e := db.Begin(ctx)
		if e != nil {
			return e
		}
		e = offerDrop(ctx, tx, d)
		if e != nil {
			tx.Rollback(ctx)
			continue
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
	}
	return nil
}
func offerDrop(ctx context.Context, tx pgx.Tx, d string) error {
	var cap int
	var cutoff time.Time
	if e := tx.QueryRow(ctx, "SELECT capacity,cutoff FROM drops WHERE id=$1 AND state='published' AND opens<=now() AND cutoff>now() FOR UPDATE", d).Scan(&cap, &cutoff); e != nil {
		return e
	}
	var used int
	if e := tx.QueryRow(ctx, "SELECT coalesce(sum(units),0) FROM orders WHERE drop_id=$1 AND (status IN ('confirmed','collected') OR (status='reserved' AND expires>now()))", d).Scan(&used); e != nil {
		return e
	}
	rows, e := tx.Query(ctx, `SELECT w.id,w.product_id,w.email,w.quantity,p.capacity,dp.limit_qty,p.price,to_jsonb(p) FROM waitlist w JOIN products p ON p.id=w.product_id JOIN drop_products dp ON dp.drop_id=w.drop_id AND dp.product_id=p.id WHERE w.drop_id=$1 AND w.status='waiting' ORDER BY w.created,w.id`, d)
	if e != nil {
		return e
	}
	type entry struct {
		id, p, email   string
		q, unit, limit int
		price          int64
		snapshot       []byte
	}
	var entries []entry
	for rows.Next() {
		var v entry
		if e = rows.Scan(&v.id, &v.p, &v.email, &v.q, &v.unit, &v.limit, &v.price, &v.snapshot); e != nil {
			rows.Close()
			return e
		}
		entries = append(entries, v)
	}
	rows.Close()
	for _, v := range entries {
		var count int
		if e = tx.QueryRow(ctx, `SELECT coalesce(sum(i.quantity),0) FROM order_items i JOIN orders o ON o.id=i.order_id WHERE o.drop_id=$1 AND i.product_id=$2 AND (o.status IN ('confirmed','collected') OR (o.status='reserved' AND o.expires>now()))`, d, v.p).Scan(&count); e != nil {
			return e
		}
		if used+v.q*v.unit > cap || count+v.q > v.limit {
			continue
		}
		var window string
		e = tx.QueryRow(ctx, `SELECT w.id FROM windows w WHERE w.drop_id=$1 AND w.ends>now() AND w.capacity-COALESCE((SELECT sum(quantity) FROM orders o WHERE o.window_id=w.id AND (o.status IN ('confirmed','collected') OR (o.status='reserved' AND o.expires>now()))),0)>=$2 ORDER BY w.starts LIMIT 1`, d, v.q).Scan(&window)
		if e != nil {
			continue
		}
		oid := id()
		_, e = tx.Exec(ctx, `INSERT INTO orders(id,drop_id,window_id,email,customer,request_key,status,quantity,units,total,expires) VALUES($1,$2,$3,$4,'Waitlist customer',$5,'reserved',$6,$7,$8,least(now()+interval '15 minutes',$9))`, oid, d, window, v.email, "offer-"+v.id, v.q, v.q*v.unit, v.price*int64(v.q), cutoff)
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO order_items VALUES($1,$2,$3,$4)", oid, v.p, v.snapshot, v.q); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "UPDATE waitlist SET status='offered' WHERE id=$1", v.id); e != nil {
			return e
		}
		token := id()
		if _, e = tx.Exec(ctx, "INSERT INTO order_access VALUES($1,$2,now()+interval '1 day')", hash(token), oid); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO notifications(id,recipient,subject,body,created) VALUES($1,$2,'Waitlist offer',$3,now())", id(), v.email, "Accept your offer before it expires: "+publicURL()+"/order/"+oid+"#token="+token); e != nil {
			return e
		}
		used += v.q * v.unit
	}
	return nil
}
