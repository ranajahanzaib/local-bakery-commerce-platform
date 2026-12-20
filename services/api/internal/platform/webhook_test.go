package platform

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stripe/stripe-go/v82"
)

func TestStripeWebhookReconciliation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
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
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_test")
	d := id()
	email := d + "@example.com"
	_, e = db.Exec(ctx, "INSERT INTO drops(id,bakery_id,name,bake_at,opens,cutoff,capacity,state) VALUES($1,'bakery-0','Webhook test',now()+interval '1 day',now()-interval '1 hour',now()+interval '1 hour',20,'published')", d)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		db.Exec(ctx, "DELETE FROM refunds WHERE order_id IN (SELECT id FROM orders WHERE drop_id=$1)", d)
		db.Exec(ctx, "DELETE FROM payments WHERE order_id IN (SELECT id FROM orders WHERE drop_id=$1)", d)
		db.Exec(ctx, "DELETE FROM order_access WHERE order_id IN (SELECT id FROM orders WHERE drop_id=$1)", d)
		db.Exec(ctx, "DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE drop_id=$1)", d)
		db.Exec(ctx, "DELETE FROM orders WHERE drop_id=$1", d)
		db.Exec(ctx, "DELETE FROM windows WHERE drop_id=$1", d)
		db.Exec(ctx, "DELETE FROM drop_products WHERE drop_id=$1", d)
		db.Exec(ctx, "DELETE FROM drops WHERE id=$1", d)
		db.Exec(ctx, "DELETE FROM notifications WHERE recipient=$1", email)
		db.Exec(ctx, "DELETE FROM webhook_events WHERE id LIKE $1", "evt_"+d+"%")
	}()
	_, e = db.Exec(ctx, "INSERT INTO windows VALUES($1,$1,now(),now()+interval '1 hour',20)", d)
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(Handler(db, false))
	defer srv.Close()
	for i := 0; i < 2; i++ {
		oid := id()
		session := "cs_" + oid
		event := "evt_" + d + fmt.Sprint(i)
		_, e = db.Exec(ctx, `INSERT INTO orders(id,drop_id,window_id,email,customer,request_key,status,quantity,units,total,expires) VALUES($1,$2,$2,$3,'Test',$1,'reserved',1,1,1200,CASE WHEN $4=0 THEN now()+interval '1 hour' ELSE now()-interval '1 hour' END)`, oid, d, email, i)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(ctx, "INSERT INTO payments(order_id,checkout_id,status,amount) VALUES($1,$2,'pending',1200)", oid, session); e != nil {
			t.Fatal(e)
		}
		body, _ := json.Marshal(map[string]any{"id": event, "object": "event", "api_version": stripe.APIVersion, "type": "checkout.session.completed", "data": map[string]any{"object": map[string]any{"id": session, "object": "checkout.session", "payment_status": "paid", "payment_intent": "pi_" + oid, "currency": "usd", "amount_total": 1200}}})
		stamp := time.Now().Unix()
		mac := hmac.New(sha256.New, []byte("whsec_test"))
		fmt.Fprintf(mac, "%d.", stamp)
		mac.Write(body)
		signature := fmt.Sprintf("t=%d,v1=%s", stamp, hex.EncodeToString(mac.Sum(nil)))
		for n := 0; n < 2; n++ {
			req, _ := http.NewRequest("POST", srv.URL+"/api/v1/webhooks/stripe", bytes.NewReader(body))
			req.Header.Set("Stripe-Signature", signature)
			res, e := http.DefaultClient.Do(req)
			if e != nil {
				t.Fatal(e)
			}
			res.Body.Close()
			if res.StatusCode != 200 {
				t.Fatalf("webhook status %d", res.StatusCode)
			}
		}
		var status string
		if e = db.QueryRow(ctx, "SELECT status FROM payments WHERE order_id=$1", oid).Scan(&status); e != nil {
			t.Fatal(e)
		}
		want := "paid"
		if i == 1 {
			want = "refund_pending"
		}
		if status != want {
			t.Fatalf("got %s want %s", status, want)
		}
	}
}
