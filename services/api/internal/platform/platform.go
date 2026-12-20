package platform

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"porchloaf/api/internal/store"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

//go:embed schema.sql
var schema string

//go:embed notifications.sql
var notificationSchema string

//go:embed compliance.sql
var complianceSchema string

//go:embed access.sql
var accessSchema string

//go:embed payments.sql
var paymentSchema string

//go:embed analytics.sql
var analyticsSchema string

//go:embed market.sql
var marketSchema string

//go:embed customer.sql
var customerSchema string

//go:embed rules.sql
var rulesSchema string

//go:embed schedules.sql
var scheduleSchema string

//go:embed memberships.sql
var membershipSchema string

//go:embed fulfillment.sql
var fulfillmentSchema string

//go:embed waitlist.sql
var waitlistSchema string

//go:embed moderation.sql
var moderationSchema string

func id() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func Init(ctx context.Context, db *pgxpool.Pool, demo bool) error {
	if e := migrate(ctx, db); e != nil {
		return e
	}
	if !demo {
		// Demo accounts have public passwords and must never be used in a live database.
		var count int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM users WHERE id IN ('demo-baker','demo-staff','demo-customer','demo-admin')").Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return errors.New("demo accounts found: use a separate database for non-demo deployments")
		}
		return nil
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	pw, _ := bcrypt.GenerateFromPassword([]byte("porchloaf-demo"), bcrypt.DefaultCost)
	for _, role := range []string{"baker", "staff", "customer", "admin"} {
		_, e = tx.Exec(ctx, "INSERT INTO users VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", "demo-"+role, role+"@porchloaf.test", string(pw), role)
		if e != nil {
			return e
		}
	}
	productNames := []string{"Country Sourdough", "Honey Wheat", "Rosemary Focaccia", "Seeded Rye", "Cinnamon Loaf"}
	names := []string{"Sunday Crumb", "Hill Country Hearth", "Eastside Flour", "Bluebonnet Bread", "Pecan & Rye"}
	cities := []string{"Austin", "Fredericksburg", "Austin", "Dallas", "Houston"}
	for i, n := range names {
		b := fmt.Sprintf("bakery-%d", i)
		p := fmt.Sprintf("product-%d", i)
		d := fmt.Sprintf("drop-%d", i)
		_, e = tx.Exec(ctx, "INSERT INTO bakeries(id,slug,name,city,description,owner_id,training) VALUES($1,$2,$3,$4,$5,'demo-baker',true) ON CONFLICT DO NOTHING", b, strings.ReplaceAll(strings.ToLower(n), " ", "-"), n, cities[i], "Small-batch breads, made slowly with care.")
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, "INSERT INTO products(id,bakery_id,name,description,price,image,ingredients,allergens,capacity,reviewed) VALUES($1,$2,$3,'A small-batch bake made with a slow fermentation.',$4,'/loaf.jpg','Bread flour, water, starter, salt','Wheat',1,true) ON CONFLICT DO NOTHING", p, b, productNames[i], []int{1100, 1300, 1500, 1400, 1250}[i])
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE products SET recipe='[{"name":"Bread flour","amount":500,"unit":"g","allergens":["wheat"],"reviewed":true},{"name":"Water","amount":375,"unit":"g","allergens":[],"reviewed":true},{"name":"Salt","amount":10,"unit":"g","allergens":[],"reviewed":true}]'::jsonb,yield_count=1 WHERE id=$1 AND recipe='[]'::jsonb`, p)
		if e != nil {
			return e
		}
		if i == 0 {
			_, e = tx.Exec(ctx, `INSERT INTO products(id,bakery_id,name,description,price,image,ingredients,allergens,capacity,yield_count,recipe,reviewed) VALUES('demo-rosemary',$1,'Rosemary Olive Loaf','A savory loaf with rosemary and olives.',1500,'/bake-1.jpg','Bread flour, water, salt, olives, rosemary','Wheat',1,1,'[{"name":"Bread flour","amount":500,"unit":"g","allergens":["wheat"],"reviewed":true},{"name":"Water","amount":375,"unit":"g","allergens":[],"reviewed":true},{"name":"Olives","amount":80,"unit":"g","allergens":[],"reviewed":true},{"name":"Salt","amount":10,"unit":"g","allergens":[],"reviewed":true},{"name":"Rosemary","amount":5,"unit":"g","allergens":[],"reviewed":true}]',true) ON CONFLICT DO NOTHING`, b)
			if e != nil {
				return e
			}
		}

		_, e = tx.Exec(ctx, "INSERT INTO drops(id,bakery_id,name,bake_at,opens,cutoff,capacity,state) VALUES($1,$2,'Saturday bake',date_trunc('day',now() AT TIME ZONE 'America/Chicago') AT TIME ZONE 'America/Chicago' + ((6-extract(dow from now() AT TIME ZONE 'America/Chicago')::int+7)%7+7)*interval '1 day' + interval '9 hours',date_trunc('day',now() AT TIME ZONE 'America/Chicago') AT TIME ZONE 'America/Chicago' + ((6-extract(dow from now() AT TIME ZONE 'America/Chicago')::int+7)%7+7)*interval '1 day' - interval '5 days' + interval '9 hours',date_trunc('day',now() AT TIME ZONE 'America/Chicago') AT TIME ZONE 'America/Chicago' + ((6-extract(dow from now() AT TIME ZONE 'America/Chicago')::int+7)%7+7)*interval '1 day' + interval '9 hours' - interval '15 hours',20,'published') ON CONFLICT DO NOTHING", d, b)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, "INSERT INTO drop_products VALUES($1,$2,20) ON CONFLICT DO NOTHING", d, p)
		if e != nil {
			return e
		}
		if i == 0 {
			_, e = tx.Exec(ctx, "INSERT INTO drop_products VALUES($1,'demo-rosemary',8) ON CONFLICT DO NOTHING", d)
			if e != nil {
				return e
			}
		}

		_, e = tx.Exec(ctx, "INSERT INTO windows SELECT $1,id,bake_at,bake_at+interval '1 hour',20 FROM drops WHERE id=$2 ON CONFLICT DO NOTHING", "window-"+d, d)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, "UPDATE bakeries SET public_zip=$1 WHERE id=$2 AND public_zip=''", []string{"78701", "78624", "78702", "75201", "77002"}[i], b)
		if e != nil {
			return e
		}

		if i == 0 || i == 2 {
			qty := 16
			total := 19200
			if i == 2 {
				qty = 20
				total = 30000
			}
			oid := fmt.Sprintf("demo-order-%d", i)
			tag, err := tx.Exec(ctx, `INSERT INTO orders(id,drop_id,window_id,email,customer,request_key,status,quantity,units,total,expires) VALUES($1,$2,$3,'demo-customer@porchloaf.test','Demo customer',$1,'confirmed',$4,$4,$5,now()) ON CONFLICT DO NOTHING`, oid, d, "window-"+d, qty, total)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				first := qty
				if i == 0 {
					first = 12
				}
				_, e = tx.Exec(ctx, "INSERT INTO order_items SELECT $1,id,to_jsonb(p),$2 FROM products p WHERE id=$3", oid, first, p)
				if e != nil {
					return e
				}
				if i == 0 {
					_, e = tx.Exec(ctx, "INSERT INTO order_items SELECT $1,id,to_jsonb(p),4 FROM products p WHERE id='demo-rosemary'", oid)
					if e != nil {
						return e
					}
				}
			}
		}
	}
	if _, e = tx.Exec(ctx, "INSERT INTO bakery_memberships VALUES('bakery-0','demo-staff','staff') ON CONFLICT DO NOTHING"); e != nil {
		return e
	}

	return tx.Commit(ctx)
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}
func Handler(db *pgxpool.Pool, demo bool) http.Handler {
	m := http.NewServeMux()
	manage(m, db, demo)
	operations(m, db)
	waitlistAccess(m, db)
	imageRoutes(m, db)
	complianceRoutes(m, db)
	customerRoutes(m, db, demo)
	accountRoutes(m, db)
	privacyRoutes(m, db)
	adminRoutes(m, db)
	moderationRoutes(m, db)
	scheduleRoutes(m, db, demo)
	cancelDropRoute(m, db, demo)
	staffRoutes(m, db)
	workspaceRoutes(m, db)
	productionRoutes(m, db)
	paymentRoutes(m, db, demo)
	analyticsRoutes(m, db)
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if db.Ping(r.Context()) != nil {
			fail(w, 503, "database unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": "ready"})
	})
	m.HandleFunc("GET /api/v1/bakeries", func(w http.ResponseWriter, r *http.Request) {
		rows, e := db.Query(r.Context(), `SELECT b.id,b.slug,b.name,b.city,b.description,d.id,d.bake_at,d.cutoff,b.public_zip,coalesce((SELECT string_agg(p.name,' ') FROM products p JOIN drop_products dp ON dp.product_id=p.id WHERE dp.drop_id=d.id),''),d.capacity-COALESCE((SELECT sum(units) FROM orders o WHERE o.drop_id=d.id AND (o.status IN ('confirmed','collected') OR (o.status='reserved' AND o.expires>now()))),0) FROM bakeries b JOIN drops d ON d.bakery_id=b.id WHERE d.state='published' AND d.cutoff>now() AND NOT b.suspended ORDER BY b.id`)
		if e != nil {
			fail(w, 500, "query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var a, b, c, d, f, g string
			var t, u time.Time
			var cap int
			var zip, products string
			if rows.Scan(&a, &b, &c, &d, &f, &g, &t, &u, &zip, &products, &cap) != nil {
				continue
			}
			out = append(out, map[string]any{"id": a, "slug": b, "name": c, "city": d, "description": f, "dropId": g, "bakeAt": t, "cutoff": u, "available": cap, "zip": zip, "products": products})
		}
		reply(w, 200, out)
	})
	m.HandleFunc("GET /api/v1/bake-drops/{id}", func(w http.ResponseWriter, r *http.Request) {
		var name string
		var bake, cut time.Time
		var cap int
		e := db.QueryRow(r.Context(), "SELECT d.name,d.bake_at,d.cutoff,d.capacity FROM drops d JOIN bakeries b ON b.id=d.bakery_id WHERE d.id=$1 AND d.state='published' AND NOT b.suspended", r.PathValue("id")).Scan(&name, &bake, &cut, &cap)
		if e != nil {
			fail(w, 404, "drop not found")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT p.id,p.name,p.description,p.price,p.ingredients,p.allergens,p.capacity,p.image,
 coalesce((SELECT CASE WHEN a.status='requirements_met' THEN (a.evidence->>'netWeightGrams')::int END FROM compliance_assessments a WHERE a.product_id=p.id ORDER BY a.created DESC,a.id DESC LIMIT 1),0),
 greatest(0,dp.limit_qty-coalesce((SELECT sum(i.quantity) FROM order_items i JOIN orders o ON o.id=i.order_id WHERE o.drop_id=dp.drop_id AND i.product_id=p.id AND (o.status IN ('confirmed','collected') OR (o.status='reserved' AND o.expires>now()))),0))
 FROM products p JOIN drop_products dp ON dp.product_id=p.id WHERE dp.drop_id=$1`, r.PathValue("id"))
		if e != nil {
			fail(w, 500, "query failed")
			return
		}
		defer rows.Close()
		products := []map[string]any{}
		for rows.Next() {
			var id, n, d, i, a, img string
			var price int64
			var units, weight, available int
			if rows.Scan(&id, &n, &d, &price, &i, &a, &units, &img, &weight, &available) == nil {
				products = append(products, map[string]any{"id": id, "name": n, "description": d, "price": price, "ingredients": i, "allergens": a, "capacity": units, "netWeightGrams": weight, "available": available, "image": func() string {
					if strings.HasPrefix(img, "products/") {
						return "/api/v1/products/" + id + "/image"
					}
					return img
				}()})
			}
		}
		wins := []map[string]any{}
		wr, e := db.Query(r.Context(), "SELECT id,starts,ends FROM windows WHERE drop_id=$1 ORDER BY starts", r.PathValue("id"))
		if e == nil {
			defer wr.Close()
			for wr.Next() {
				var id string
				var a, b time.Time
				if wr.Scan(&id, &a, &b) == nil {
					wins = append(wins, map[string]any{"id": id, "starts": a, "ends": b})
				}
			}
		}
		reply(w, 200, map[string]any{"name": name, "bakeAt": bake, "cutoff": cut, "capacity": cap, "products": products, "windows": wins})
	})
	m.HandleFunc("POST /api/v1/login", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Email, Password string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil {
			fail(w, 400, "Invalid request")
			return
		}
		queries := store.New(db)
		account, err := queries.GetLogin(r.Context(), strings.ToLower(q.Email))
		if err != nil || bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(q.Password)) != nil {
			fail(w, 401, "Invalid credentials")
			return
		}
		role := account.Role
		token := id()
		if err = queries.CreateSession(r.Context(), store.CreateSessionParams{Token: hash(token), UserID: pgtype.Text{String: account.ID, Valid: true}}); err != nil {
			fail(w, 500, "Session failed")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "porch_session", Value: token, Path: "/", HttpOnly: true, Secure: !demo, SameSite: http.SameSiteStrictMode, MaxAge: 86400})
		reply(w, 200, map[string]string{"role": role})
	})
	m.HandleFunc("GET /api/v1/dashboard", func(w http.ResponseWriter, r *http.Request) {
		c, e := r.Cookie("porch_session")
		if e != nil {
			fail(w, 401, "Sign in required")
			return
		}
		var uid, role string
		if db.QueryRow(r.Context(), "SELECT u.id,u.role FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token=$1 AND s.expires>now()", hash(c.Value)).Scan(&uid, &role) != nil || role != "baker" {
			fail(w, 403, "Access denied")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT b.name,d.id,d.name,d.bake_at,d.cutoff,d.capacity,COALESCE(sum(o.units) FILTER(WHERE o.status IN ('confirmed','collected')),0),COALESCE(sum(o.total) FILTER(WHERE o.status IN ('confirmed','collected')),0),count(o.id) FILTER(WHERE o.status='confirmed') FROM bakeries b JOIN drops d ON d.bakery_id=b.id LEFT JOIN orders o ON o.drop_id=d.id WHERE b.owner_id=$1 GROUP BY b.name,d.id ORDER BY d.bake_at`, uid)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var bakery, id, name string
			var bake, cut time.Time
			var cap, used, total, count int64
			if rows.Scan(&bakery, &id, &name, &bake, &cut, &cap, &used, &total, &count) == nil {
				out = append(out, map[string]any{"bakery": bakery, "id": id, "name": name, "bakeAt": bake, "cutoff": cut, "capacity": cap, "reserved": used, "revenue": total, "orders": count})
			}
		}
		reply(w, 200, out)
	})
	reservationRoute(m, db, demo)
	m.HandleFunc("POST /api/v1/payments/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !demo {
			liveCheckout(w, r, db)

			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		var status, email string
		e = tx.QueryRow(ctx, "SELECT status,email FROM orders WHERE id=$1 FOR UPDATE", r.PathValue("id")).Scan(&status, &email)
		if e != nil {
			fail(w, 404, "Order not found")
			return
		}
		if status == "confirmed" {
			reply(w, 200, map[string]string{"status": status})
			return
		}
		tag, e := tx.Exec(ctx, "UPDATE orders SET status='confirmed' WHERE id=$1 AND status='reserved' AND expires>now()", r.PathValue("id"))
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409, "Reservation expired")
			return
		}
		_, e = tx.Exec(ctx, "UPDATE waitlist w SET status='accepted' FROM orders o WHERE o.id=$1 AND o.request_key='offer-'||w.id AND w.status='offered'", r.PathValue("id"))
		if e != nil {
			fail(w, 500, "Offer update failed")
			return
		}
		token := id()
		_, e = tx.Exec(ctx, "INSERT INTO order_access VALUES($1,$2,now()+interval '30 days')", hash(token), r.PathValue("id"))
		if e != nil {
			fail(w, 500, "Access token failed")
			return
		}
		_, e = tx.Exec(ctx, "INSERT INTO notifications(id,recipient,subject,body,created) VALUES($1,$2,'Order confirmed',$3,now())", id(), email, "Your pickup order is confirmed. Order "+r.PathValue("id")+"\n"+publicURL()+"/order/"+r.PathValue("id")+"#token="+token)
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Confirmation failed")
			return
		}
		reply(w, 200, map[string]string{"status": "confirmed", "token": token})
	})
	_ = errors.New
	_ = pgx.ErrNoRows
	return secureHandler(m, demo)
}
