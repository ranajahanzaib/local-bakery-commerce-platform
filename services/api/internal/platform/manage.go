package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"porchloaf/api/internal/recipe"
	"porchloaf/api/internal/store"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func owner(ctx context.Context, db *pgxpool.Pool, r *http.Request) string {
	c, e := r.Cookie("porch_session")
	if e != nil {
		return ""
	}
	uid, _ := store.New(db).SessionBaker(ctx, hash(c.Value))
	return uid
}
func manage(m *http.ServeMux, db *pgxpool.Pool, demo bool) {
	m.HandleFunc("GET /api/v1/workspace", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT b.id,b.name,COALESCE((SELECT json_agg(json_build_object('id',p.id,'name',p.name)) FROM products p WHERE p.bakery_id=b.id),'[]'::json) FROM bakeries b WHERE owner_id=$1`, uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var id, name string
			var products json.RawMessage
			if rows.Scan(&id, &name, &products) == nil {
				out = append(out, map[string]any{"id": id, "name": name, "products": products})
			}
		}
		reply(w, 200, out)
	})
	m.HandleFunc("POST /api/v1/register", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Email, Password string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || !strings.Contains(q.Email, "@") || len(q.Password) < 12 || len(q.Password) > 72 {
			fail(w, 400, "Email and password of 12–72 bytes required")
			return
		}
		pw, e := bcrypt.GenerateFromPassword([]byte(q.Password), bcrypt.DefaultCost)
		if e != nil {
			fail(w, 400, "Invalid password")
			return
		}
		_, e = db.Exec(r.Context(), "INSERT INTO users VALUES($1,$2,$3,'baker')", id(), strings.ToLower(strings.TrimSpace(q.Email)), string(pw))
		if e != nil {
			fail(w, 409, "Account could not be created")
			return
		}
		reply(w, 201, map[string]string{"status": "created"})
	})
	m.HandleFunc("POST /api/v1/bakeries", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Baker sign in required")
			return
		}
		var q struct {
			Name, Slug, City, Description, Timezone, Zip string
			Training                                     bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil || q.Name == "" || q.City == "" || q.Description == "" || q.Slug == "" || strings.Trim(q.Slug, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" || !q.Training {
			fail(w, 400, "Complete bakery details and confirm training")
			return
		}
		if _, e := time.LoadLocation(q.Timezone); e != nil {
			fail(w, 400, "Invalid IANA time zone")
			return
		}
		bid := id()
		_, e := db.Exec(r.Context(), "INSERT INTO bakeries(id,slug,name,city,description,owner_id,timezone,training,public_zip) VALUES($1,$2,$3,$4,$5,$6,$7,true,$8)", bid, q.Slug, q.Name, q.City, q.Description, uid, q.Timezone, q.Zip)
		if e != nil {
			fail(w, 409, "Bakery could not be created")
			return
		}
		reply(w, 201, map[string]string{"id": bid})
	})
	m.HandleFunc("POST /api/v1/products", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Baker sign in required")
			return
		}
		var q struct {
			BakeryID, Name, Description, Ingredients, Allergens string
			Price                                               int64
			Capacity, Yield                                     int
			Reviewed                                            bool
			Recipe                                              json.RawMessage
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&q) != nil || q.Name == "" || q.Price < 0 || q.Capacity < 1 || q.Yield < 1 || !q.Reviewed || !json.Valid(q.Recipe) {
			fail(w, 400, "Complete recipe and reviewed allergen information required")
			return
		}
		var components []recipe.Component
		if json.Unmarshal(q.Recipe, &components) != nil {
			fail(w, 400, "Invalid recipe")
			return
		}
		ingredients, allergens, err := recipe.Analyze(components)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		q.Ingredients = ingredients
		q.Allergens = allergens
		pid := id()
		tag, e := db.Exec(r.Context(), `INSERT INTO products(id,bakery_id,name,description,price,ingredients,allergens,capacity,yield_count,recipe,reviewed) SELECT $1,id,$3,$4,$5,$6,$7,$8,$9,$10,true FROM bakeries WHERE id=$2 AND owner_id=$11`, pid, q.BakeryID, q.Name, q.Description, q.Price, q.Ingredients, q.Allergens, q.Capacity, q.Yield, q.Recipe, uid)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 403, "Bakery access denied")
			return
		}
		reply(w, 201, map[string]string{"id": pid})
	})
	m.HandleFunc("POST /api/v1/bake-drops", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Baker sign in required")
			return
		}
		var q struct {
			BakeryID, ProductID, Name                     string
			BakeAt, Opens, Cutoff, PickupStart, PickupEnd time.Time
			Capacity, ProductLimit, PickupCapacity        int
			Products                                      []DropProduct
			Windows                                       []PickupConfig
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil || q.Name == "" || q.Capacity < 1 || !q.Opens.Before(q.Cutoff) || !q.Cutoff.Before(q.BakeAt) {
			fail(w, 400, "Invalid drop schedule or capacity")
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
		did := id()
		_, e = tx.Exec(ctx, "INSERT INTO drops(id,bakery_id,name,bake_at,opens,cutoff,capacity,state) VALUES($1,$2,$3,$4,$5,$6,$7,'published')", did, q.BakeryID, q.Name, q.BakeAt, q.Opens, q.Cutoff, q.Capacity)
		for _, p := range q.Products {
			if e != nil {
				break
			}
			_, e = tx.Exec(ctx, "INSERT INTO drop_products VALUES($1,$2,$3)", did, p.ProductID, p.Limit)
		}
		for _, p := range q.Windows {
			if e != nil {
				break
			}
			_, e = tx.Exec(ctx, "INSERT INTO windows VALUES($1,$2,$3,$4,$5)", id(), did, p.Start, p.End, p.Capacity)
		}
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Publication failed")
			return
		}
		reply(w, 201, map[string]string{"id": did})
	})
}
