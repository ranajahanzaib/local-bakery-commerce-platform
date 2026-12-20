package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCapacityConcurrent(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = Init(ctx, db, true); e != nil {
		t.Fatal(e)
	}
	if e = Init(ctx, db, false); e == nil {
		t.Fatal("non-demo initialization must reject databases containing demo accounts")
	}
	suffix := id()
	_, e = db.Exec(ctx, "INSERT INTO drops(id,bakery_id,name,bake_at,opens,cutoff,capacity,state) VALUES($1,'bakery-0','Concurrency test',now()+interval '1 day',now()-interval '1 hour',now()+interval '1 hour',20,'published')", suffix)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		db.Exec(ctx, "DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE drop_id=$1)", suffix)
		db.Exec(ctx, "DELETE FROM order_access WHERE order_id IN (SELECT id FROM orders WHERE drop_id=$1)", suffix)
		db.Exec(ctx, "DELETE FROM orders WHERE drop_id=$1", suffix)
		db.Exec(ctx, "DELETE FROM notifications WHERE recipient='test@example.com'")
		db.Exec(ctx, "DELETE FROM windows WHERE drop_id=$1", suffix)
		db.Exec(ctx, "DELETE FROM drop_products WHERE drop_id=$1", suffix)
		db.Exec(ctx, "DELETE FROM drops WHERE id=$1", suffix)
	}()
	if _, e = db.Exec(ctx, "INSERT INTO drop_products VALUES($1,'product-0',20)", suffix); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, "INSERT INTO windows VALUES($1,$1,now(),now()+interval '1 hour',20)", suffix); e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(Handler(db, true))
	defer srv.Close()
	var wg sync.WaitGroup
	var confirmed atomic.Int32
	for i := 0; i < 120; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body, _ := json.Marshal(map[string]any{"dropID": suffix, "productID": "product-0", "windowID": suffix, "email": "test@example.com", "customer": "Test", "key": fmt.Sprintf("%s-%d", suffix, i), "quantity": 1})
			res, e := http.Post(srv.URL+"/api/v1/reservations", "application/json", bytes.NewReader(body))
			if e != nil {
				t.Error(e)
				return
			}
			var result struct{ ID string }
			json.NewDecoder(res.Body).Decode(&result)
			res.Body.Close()
			if res.StatusCode == 201 {
				p, e := http.Post(srv.URL+"/api/v1/payments/"+result.ID, "application/json", nil)
				if e != nil {
					t.Error(e)
					return
				}
				p.Body.Close()
				if p.StatusCode == 200 {
					confirmed.Add(1)
				}
			}
		}(i)
	}
	wg.Wait()
	if confirmed.Load() != 20 {
		t.Fatalf("confirmed %d, want 20", confirmed.Load())
	}
}
