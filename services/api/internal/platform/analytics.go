package platform

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func analyticsRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/analytics/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var name string
		if db.QueryRow(r.Context(), "SELECT name FROM bakeries WHERE id=$1 AND owner_id=$2", r.PathValue("id"), uid).Scan(&name) != nil {
			fail(w, 404, "Bakery not found")
			return
		}
		year := time.Now().In(time.FixedZone("Central", -6*3600)).Year()
		var revenue, external, orders, collected, customers, repeat, wait, cancelled int64
		e := db.QueryRow(r.Context(), `SELECT coalesce(sum(o.total) FILTER(WHERE o.status IN ('confirmed','collected')),0),count(*) FILTER(WHERE o.status IN ('confirmed','collected')),count(*) FILTER(WHERE o.status='collected'),count(DISTINCT o.email) FILTER(WHERE o.status IN ('confirmed','collected')),count(*) FILTER(WHERE o.status='cancelled') FROM orders o JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id WHERE b.id=$1 AND extract(year from o.created AT TIME ZONE b.timezone)=$2`, r.PathValue("id"), year).Scan(&revenue, &orders, &collected, &customers, &cancelled)
		if e != nil {
			fail(w, 500, "Analytics query failed")
			return
		}
		if db.QueryRow(r.Context(), "SELECT coalesce(sum(amount),0) FROM external_income_entries WHERE bakery_id=$1 AND year=$2", r.PathValue("id"), year).Scan(&external) != nil {
			fail(w, 500, "Analytics query failed")
			return
		}
		repeat = orders - customers
		db.QueryRow(r.Context(), `SELECT count(*) FROM waitlist w JOIN drops d ON d.id=w.drop_id WHERE d.bakery_id=$1 AND extract(year from w.created AT TIME ZONE 'America/Chicago')=$2`, r.PathValue("id"), year).Scan(&wait)
		rows, e := db.Query(r.Context(), `SELECT d.id,d.name,d.bake_at,d.capacity,coalesce(sum(o.units) FILTER(WHERE o.status IN ('confirmed','collected')),0),coalesce(sum(o.total) FILTER(WHERE o.status IN ('confirmed','collected')),0) FROM drops d LEFT JOIN orders o ON o.drop_id=d.id WHERE d.bakery_id=$1 AND extract(year from d.bake_at AT TIME ZONE 'America/Chicago')=$2 GROUP BY d.id ORDER BY d.bake_at`, r.PathValue("id"), year)
		if e != nil {
			fail(w, 500, "Analytics query failed")
			return
		}
		defer rows.Close()
		days := []map[string]any{}
		for rows.Next() {
			var id, n string
			var bake time.Time
			var cap, used, total int64
			if rows.Scan(&id, &n, &bake, &cap, &used, &total) == nil {
				days = append(days, map[string]any{"id": id, "name": n, "bakeAt": bake, "capacity": cap, "reserved": used, "revenue": total})
			}
		}
		reply(w, 200, map[string]any{"bakery": name, "year": year, "platformRevenue": revenue, "externalIncome": external, "orders": orders, "collected": collected, "customers": customers, "repeatOrders": repeat, "waitlist": wait, "cancelled": cancelled, "days": days})
	})
	m.HandleFunc("POST /api/v1/analytics/{id}/income", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var q struct {
			Year   int
			Amount int64
			Note   string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || q.Year < 2000 || q.Year > time.Now().Year() || q.Amount < 0 || q.Note == "" {
			fail(w, 400, "Invalid income entry")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		tag, e := tx.Exec(ctx, "INSERT INTO external_income_entries(id,bakery_id,year,amount,note) SELECT $1,id,$3,$4,$5 FROM bakeries WHERE id=$2 AND owner_id=$6", id(), r.PathValue("id"), q.Year, q.Amount, q.Note, uid)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 404, "Bakery not found")
			return
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_events(id,user_id,action,resource) VALUES($1,$2,'income.created',$3)", id(), uid, r.PathValue("id")); e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Save failed")
			return
		}
		reply(w, 201, map[string]string{"status": "recorded"})
	})
}
