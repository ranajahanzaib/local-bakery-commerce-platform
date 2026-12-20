package platform

import (
	"encoding/json"
	"net/http"
	"porchloaf/api/internal/recipe"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

func productionRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("GET /api/v1/production-plan/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := operationsUser(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT i.snapshot,sum(i.quantity) FROM order_items i JOIN orders o ON o.id=i.order_id JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id WHERE d.id=$1 AND (b.owner_id=$2 OR EXISTS(SELECT 1 FROM bakery_memberships m WHERE m.bakery_id=b.id AND m.user_id=$2 AND m.role='staff')) AND o.status IN ('confirmed','collected') AND d.cutoff<=now() GROUP BY i.snapshot`, r.PathValue("id"), uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		batches := []map[string]any{}
		totals := map[string]recipe.Requirement{}
		warnings := []string{}
		for rows.Next() {
			var raw []byte
			var qty int
			if rows.Scan(&raw, &qty) != nil {
				fail(w, 500, "Query failed")
				return
			}
			var p struct {
				Name   string             `json:"name"`
				Yield  int                `json:"yield_count"`
				Recipe []recipe.Component `json:"recipe"`
			}
			if json.Unmarshal(raw, &p) != nil {
				warnings = append(warnings, "Invalid recipe snapshot")
				continue
			}
			count, req, e := recipe.Scale(p.Recipe, p.Yield, qty)
			if e != nil {
				warnings = append(warnings, p.Name+": recipe requires review")
				continue
			}
			batches = append(batches, map[string]any{"product": p.Name, "quantity": qty, "batches": count})
			for _, v := range req {
				k := v.Name + "|" + v.Unit
				old := totals[k]
				v.Amount += old.Amount
				totals[k] = v
			}
		}
		ingredients := []recipe.Requirement{}
		for _, v := range totals {
			ingredients = append(ingredients, v)
		}
		sort.Slice(ingredients, func(i, j int) bool {
			return ingredients[i].Name+ingredients[i].Unit < ingredients[j].Name+ingredients[j].Unit
		})
		reply(w, 200, map[string]any{"batches": batches, "ingredients": ingredients, "warnings": warnings})
	})
}
