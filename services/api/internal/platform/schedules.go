package platform

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func scheduleRoutes(m *http.ServeMux, db *pgxpool.Pool, demo bool) {
	m.HandleFunc("POST /api/v1/schedules", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct {
			BakeryID, ProductID, Name                     string
			BakeAt, Opens, Cutoff, PickupStart, PickupEnd time.Time
			Capacity, ProductLimit, PickupCapacity, Weeks int
			Products                                      []DropProduct
			Windows                                       []PickupConfig
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil || q.Weeks < 1 || q.Weeks > 12 || q.Name == "" || q.Capacity < 1 || !q.Opens.Before(q.Cutoff) || !q.Cutoff.Before(q.BakeAt) {
			fail(w, 400, "Invalid schedule")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		if len(q.Products) == 0 {
			q.Products = []DropProduct{{q.ProductID, q.ProductLimit}}
		}
		if len(q.Windows) == 0 {
			q.Windows = []PickupConfig{{q.PickupStart, q.PickupEnd, q.PickupCapacity}}
		}
		if !validWindows(q.Windows) {
			fail(w, 400, "Invalid pickup windows")
			return
		}
		if err := validateProducts(ctx, tx, q.BakeryID, uid, q.Products, demo); err != nil {
			fail(w, 409, err.Error())
			return
		}
		var zone string
		if tx.QueryRow(ctx, "SELECT timezone FROM bakeries WHERE id=$1", q.BakeryID).Scan(&zone) != nil {
			fail(w, 404, "Bakery unavailable")
			return
		}
		loc, e := time.LoadLocation(zone)
		if e != nil {
			fail(w, 400, "Invalid bakery time zone")
			return
		}
		raw, _ := json.Marshal(q)
		sid := id()
		if _, e = tx.Exec(ctx, "INSERT INTO bake_schedules(id,bakery_id,template,weeks) VALUES($1,$2,$3,$4)", sid, q.BakeryID, raw, q.Weeks); e != nil {
			fail(w, 500, "Schedule save failed")
			return
		}
		ids := []string{}
		for i := 0; i < q.Weeks; i++ {
			shift := func(t time.Time) time.Time { return t.In(loc).AddDate(0, 0, 7*i) }
			d := id()
			ids = append(ids, d)
			_, e = tx.Exec(ctx, "INSERT INTO drops(id,bakery_id,name,bake_at,opens,cutoff,capacity,state,schedule_id) VALUES($1,$2,$3,$4,$5,$6,$7,'published',$8)", d, q.BakeryID, q.Name, shift(q.BakeAt), shift(q.Opens), shift(q.Cutoff), q.Capacity, sid)
			for _, p := range q.Products {
				if e != nil {
					break
				}
				_, e = tx.Exec(ctx, "INSERT INTO drop_products VALUES($1,$2,$3)", d, p.ProductID, p.Limit)
			}
			for _, p := range q.Windows {
				if e != nil {
					break
				}
				_, e = tx.Exec(ctx, "INSERT INTO windows VALUES($1,$2,$3,$4,$5)", id(), d, shift(p.Start), shift(p.End), p.Capacity)
			}
			if e != nil {
				fail(w, 500, "Drop generation failed")
				return
			}
		}
		if tx.Commit(ctx) != nil {
			fail(w, 500, "Commit failed")
			return
		}
		reply(w, 201, map[string]any{"id": sid, "drops": ids})
	})
	m.HandleFunc("PATCH /api/v1/bake-drops/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct {
			Name     string
			Capacity int
			Cutoff   time.Time
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || q.Name == "" || q.Capacity < 1 {
			fail(w, 400, "Invalid drop")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var used int
		if tx.QueryRow(ctx, `SELECT d.capacity FROM drops d JOIN bakeries b ON b.id=d.bakery_id WHERE d.id=$1 AND b.owner_id=$2 AND d.state='published' AND d.cutoff>now() FOR UPDATE OF d`, r.PathValue("id"), uid).Scan(new(int)) != nil {
			fail(w, 404, "Editable drop not found")
			return
		}
		if tx.QueryRow(ctx, "SELECT coalesce(sum(units),0) FROM orders WHERE drop_id=$1 AND (status IN ('confirmed','collected') OR (status='reserved' AND expires>now()))", r.PathValue("id")).Scan(&used) != nil || q.Capacity < used {
			fail(w, 409, "Capacity below existing reservations")
			return
		}
		tag, e := tx.Exec(ctx, "UPDATE drops SET name=$1,capacity=$2,cutoff=$3 WHERE id=$4 AND $3>opens AND $3<bake_at AND $3>now()", q.Name, q.Capacity, q.Cutoff, r.PathValue("id"))
		if e != nil || tag.RowsAffected() != 1 || tx.Commit(ctx) != nil {
			fail(w, 409, "Invalid cutoff or update failed")
			return
		}
		reply(w, 200, map[string]string{"status": "updated"})
	})
}
