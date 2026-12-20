package platform

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func workspaceRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	queries := map[string]string{
		"products":   `SELECT id,name,description,price,ingredients,allergens,capacity FROM products WHERE bakery_id=$1`,
		"recipes":    `SELECT id,name,yield_count,recipe FROM products WHERE bakery_id=$1`,
		"labels":     `SELECT id,name,ingredients,allergens,reviewed FROM products WHERE bakery_id=$1`,
		"compliance": `SELECT p.id,p.name,coalesce(a.status,'review_required') AS status,a.pack_version FROM products p LEFT JOIN LATERAL (SELECT status,pack_version FROM compliance_assessments WHERE product_id=p.id ORDER BY created DESC,id DESC LIMIT 1) a ON true WHERE p.bakery_id=$1`,
		"drops":      `SELECT id,name,bake_at,opens,cutoff,capacity,state FROM drops WHERE bakery_id=$1 ORDER BY bake_at`,
		"calendar":   `SELECT id,name,bake_at,cutoff,capacity FROM drops WHERE bakery_id=$1 ORDER BY bake_at`,
		"orders":     `SELECT o.id,o.customer,o.quantity,o.total,o.status,o.fulfillment FROM orders o JOIN drops d ON d.id=o.drop_id WHERE d.bakery_id=$1 ORDER BY o.created DESC`,
		"pickups":    `SELECT o.id,o.customer,o.quantity,o.fulfillment,w.starts FROM orders o JOIN drops d ON d.id=o.drop_id JOIN windows w ON w.id=o.window_id WHERE d.bakery_id=$1 AND o.status IN ('confirmed','collected') ORDER BY w.starts`,
		"production": `SELECT id,name,bake_at,cutoff FROM drops WHERE bakery_id=$1 ORDER BY bake_at`,
		"waitlist":   `SELECT w.id,p.name,w.quantity,w.status,w.created FROM waitlist w JOIN drops d ON d.id=w.drop_id JOIN products p ON p.id=w.product_id WHERE d.bakery_id=$1 ORDER BY w.created`,
		"customers":  `SELECT o.customer,count(*) AS orders FROM orders o JOIN drops d ON d.id=o.drop_id WHERE d.bakery_id=$1 AND o.status IN ('confirmed','collected') GROUP BY o.customer`,
		"settings":   `SELECT name,slug,city,public_zip,timezone,training FROM bakeries WHERE id=$1`,
	}
	m.HandleFunc("GET /api/v1/workspace/{id}/{section}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var ok bool
		if db.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM bakeries WHERE id=$1 AND owner_id=$2)", r.PathValue("id"), uid).Scan(&ok) != nil || !ok {
			fail(w, 404, "Bakery not found")
			return
		}
		query, ok := queries[r.PathValue("section")]
		if !ok {
			fail(w, 404, "Section not found")
			return
		}
		var data json.RawMessage
		if db.QueryRow(r.Context(), "SELECT coalesce(json_agg(row_to_json(t)),'[]'::json) FROM ("+query+" LIMIT 500) t", r.PathValue("id")).Scan(&data) != nil {
			fail(w, 500, "Query failed")
			return
		}
		reply(w, 200, data)
	})
}
