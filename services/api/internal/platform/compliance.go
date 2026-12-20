package platform

import (
	"encoding/json"
	"net/http"
	"porchloaf/api/internal/compliance"
	"porchloaf/api/internal/recipe"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func complianceRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	m.HandleFunc("POST /api/v1/compliance/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var evidence compliance.Evidence
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&evidence) != nil {
			fail(w, 400, "Invalid evidence")
			return
		}
		var rawRecipe []byte
		if db.QueryRow(r.Context(), "SELECT p.recipe FROM products p JOIN bakeries b ON b.id=p.bakery_id WHERE p.id=$1 AND b.owner_id=$2", r.PathValue("id"), uid).Scan(&rawRecipe) != nil {
			fail(w, 404, "Product not found")
			return
		}
		var components []recipe.Component
		if json.Unmarshal(rawRecipe, &components) != nil {
			evidence.AllergensReviewed = false
		} else if _, _, err := recipe.Analyze(components); err != nil {
			evidence.AllergensReviewed = false
		}
		pack, err := activePack(r.Context(), db)
		if err != nil {
			fail(w, 503, "Rule pack unavailable")
			return
		}
		result := compliance.EvaluatePack(pack, evidence, time.Now())
		raw, _ := json.Marshal(evidence)
		out, _ := json.Marshal(result)
		tag, e := db.Exec(r.Context(), `INSERT INTO compliance_assessments(id,product_id,pack_version,evidence,result,status) SELECT $1,p.id,$2,$3,$4,$5 FROM products p JOIN bakeries b ON b.id=p.bakery_id WHERE p.id=$6 AND b.owner_id=$7`, id(), result.Version, raw, out, result.Status, r.PathValue("id"), uid)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 404, "Product not found")
			return
		}
		reply(w, 200, result)
	})
	m.HandleFunc("GET /api/v1/compliance/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var result json.RawMessage
		if db.QueryRow(r.Context(), `SELECT a.result FROM compliance_assessments a JOIN products p ON p.id=a.product_id JOIN bakeries b ON b.id=p.bakery_id WHERE p.id=$1 AND b.owner_id=$2 ORDER BY a.created DESC,a.id DESC LIMIT 1`, r.PathValue("id"), uid).Scan(&result) != nil {
			fail(w, 404, "Assessment not found")
			return
		}
		reply(w, 200, result)
	})
}
