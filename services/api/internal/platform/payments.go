package platform

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"porchloaf/api/internal/integrations"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stripe/stripe-go/v82"
)

func paymentRoutes(m *http.ServeMux, db *pgxpool.Pool, demo bool) {
	m.HandleFunc("GET /api/v1/config", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]bool{"demo": demo, "stripe": !demo && os.Getenv("STRIPE_SECRET_KEY") != "" && os.Getenv("STRIPE_WEBHOOK_SECRET") != ""})
	})
	m.HandleFunc("POST /api/v1/bakeries/{id}/stripe", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		key := os.Getenv("STRIPE_SECRET_KEY")
		if demo || key == "" {
			fail(w, 503, "Stripe Connect is not configured")
			return
		}
		var account, email string
		if db.QueryRow(r.Context(), `SELECT coalesce(b.stripe_account,''),u.email FROM bakeries b JOIN users u ON u.id=b.owner_id WHERE b.id=$1 AND b.owner_id=$2`, r.PathValue("id"), uid).Scan(&account, &email) != nil {
			fail(w, 404, "Bakery not found")
			return
		}
		c := integrations.NewConnect(key)
		if account == "" {
			var e error
			account, e = c.CreateSeller(r.Context(), email)
			if e != nil {
				fail(w, 502, "Seller creation failed")
				return
			}
			tag, e := db.Exec(r.Context(), "UPDATE bakeries SET stripe_account=$1 WHERE id=$2 AND owner_id=$3 AND stripe_account IS NULL", account, r.PathValue("id"), uid)
			if e != nil || tag.RowsAffected() != 1 {
				fail(w, 409, "Seller setup changed")
				return
			}
		}
		link, e := c.OnboardingLink(r.Context(), account, publicURL()+"/dashboard", publicURL()+"/dashboard")
		if e != nil {
			fail(w, 502, "Onboarding link failed")
			return
		}
		reply(w, 200, map[string]string{"url": link})
	})
	if demo {
		return
	}
	m.HandleFunc("POST /api/v1/webhooks/stripe", func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
		if secret == "" {
			fail(w, 503, "Webhook not configured")
			return
		}
		body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if e != nil {
			fail(w, 400, "Invalid body")
			return
		}
		event, e := integrations.VerifyStripeEvent(body, r.Header.Get("Stripe-Signature"), secret)
		if e != nil {
			fail(w, 400, "Invalid signature")
			return
		}
		if event.Type == "refund.updated" {
			var refund stripe.Refund
			if json.Unmarshal(event.Data.Raw, &refund) != nil || refund.PaymentIntent == nil {
				fail(w, 400, "Invalid refund event")
				return
			}
			if refund.Status != "succeeded" {
				reply(w, 200, map[string]string{"status": "ignored"})
				return
			}
			ctx := r.Context()
			tx, e := db.Begin(ctx)
			if e != nil {
				fail(w, 500, "Transaction failed")
				return
			}
			defer tx.Rollback(ctx)
			tag, e := tx.Exec(ctx, "INSERT INTO webhook_events(id) VALUES($1) ON CONFLICT DO NOTHING", event.ID)
			if e != nil {
				fail(w, 500, "Event recording failed")
				return
			}
			if tag.RowsAffected() == 0 {
				reply(w, 200, map[string]string{"status": "duplicate"})
				return
			}
			var order, email string
			if tx.QueryRow(ctx, "UPDATE refunds SET status='completed' WHERE intent_id=$1 AND status<>'completed' RETURNING order_id", refund.PaymentIntent.ID).Scan(&order) == nil {
				if tx.QueryRow(ctx, "SELECT email FROM orders WHERE id=$1", order).Scan(&email) != nil {
					fail(w, 500, "Order unavailable")
					return
				}
				if _, e = tx.Exec(ctx, "INSERT INTO notifications(id,recipient,subject,body,created) VALUES($1,$2,'Refund confirmed',$3,now())", id(), email, "Your refund has been processed."); e != nil {
					fail(w, 500, "Notification failed")
					return
				}
			}
			if tx.Commit(ctx) != nil {
				fail(w, 500, "Commit failed")
				return
			}
			reply(w, 200, map[string]string{"status": "processed"})
			return
		}
		if event.Type != "checkout.session.completed" && event.Type != "checkout.session.async_payment_succeeded" {
			reply(w, 200, map[string]string{"status": "ignored"})
			return
		}
		var session stripe.CheckoutSession
		if json.Unmarshal(event.Data.Raw, &session) != nil || session.PaymentStatus != "paid" || session.PaymentIntent == nil {
			fail(w, 400, "Invalid payment event")
			return
		}
		ctx := r.Context()
		tx, e := db.Begin(ctx)
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback(ctx)
		tag, e := tx.Exec(ctx, "INSERT INTO webhook_events(id) VALUES($1) ON CONFLICT DO NOTHING", event.ID)
		if e != nil {
			fail(w, 500, "Event recording failed")
			return
		}
		if tag.RowsAffected() == 0 {
			reply(w, 200, map[string]string{"status": "duplicate"})
			return
		}
		var order, status, currency string
		var amount int64
		var expires time.Time
		e = tx.QueryRow(ctx, `SELECT o.id,o.status,o.total,o.expires,'usd' FROM payments p JOIN orders o ON o.id=p.order_id WHERE p.checkout_id=$1`, session.ID).Scan(&order, &status, &amount, &expires, &currency)
		if e != nil {
			fail(w, 503, "Payment not yet recorded")
			return
		}
		if session.Currency != stripe.Currency(currency) || session.AmountTotal != amount {
			fail(w, 400, "Payment amount mismatch")
			return
		}
		intent := session.PaymentIntent.ID
		if status == "confirmed" || status == "collected" {
			if tx.Commit(ctx) != nil {
				fail(w, 500, "Commit failed")
				return
			}
			reply(w, 200, map[string]string{"status": "confirmed"})
			return
		}
		// Lock the drop before confirming an expiring reservation or queuing a refund.
		if _, e = tx.Exec(ctx, "SELECT d.id FROM drops d JOIN orders o ON o.drop_id=d.id WHERE o.id=$1 FOR UPDATE OF d", order); e != nil {
			fail(w, 500, "Lock failed")
			return
		}
		if tx.QueryRow(ctx, "SELECT status,expires FROM orders WHERE id=$1 FOR UPDATE", order).Scan(&status, &expires) != nil {
			fail(w, 500, "Order lock failed")
			return
		}
		if status == "confirmed" || status == "collected" {
			if tx.Commit(ctx) != nil {
				fail(w, 500, "Commit failed")
				return
			}
			reply(w, 200, map[string]string{"status": "confirmed"})
			return
		}
		if status == "reserved" && time.Now().Before(expires) {
			_, e = tx.Exec(ctx, "UPDATE orders SET status='confirmed' WHERE id=$1", order)
			if e == nil {
				_, e = tx.Exec(ctx, "UPDATE payments SET status='paid',intent_id=$1 WHERE order_id=$2", intent, order)
			}
			if e == nil {
				_, e = tx.Exec(ctx, "UPDATE waitlist w SET status='accepted' FROM orders o WHERE o.id=$1 AND o.request_key='offer-'||w.id AND w.status='offered'", order)
			}
			token := id()
			if e == nil {
				_, e = tx.Exec(ctx, "INSERT INTO order_access VALUES($1,$2,now()+interval '30 days')", hash(token), order)
			}
			if e == nil {
				_, e = tx.Exec(ctx, `INSERT INTO notifications(id,recipient,subject,body,created) SELECT $1,email,'Order confirmed',$2,now() FROM orders WHERE id=$3`, id(), publicURL()+"/order/"+order+"#token="+token, order)
			}
		} else {
			_, e = tx.Exec(ctx, "UPDATE payments SET status='refund_pending',intent_id=$1 WHERE order_id=$2", intent, order)
			if e == nil {
				_, e = tx.Exec(ctx, "INSERT INTO refunds(order_id,intent_id) VALUES($1,$2) ON CONFLICT DO NOTHING", order, intent)
			}
		}
		if e != nil || tx.Commit(ctx) != nil {
			fail(w, 500, "Reconciliation failed")
			return
		}
		reply(w, 200, map[string]string{"status": "processed"})
	})
}
func liveCheckout(w http.ResponseWriter, r *http.Request, db *pgxpool.Pool) {
	key := os.Getenv("STRIPE_SECRET_KEY")
	if key == "" || os.Getenv("STRIPE_WEBHOOK_SECRET") == "" {
		fail(w, 503, "Stripe checkout is not configured")
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if len(token) != 32 {
		fail(w, 401, "Reservation access required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	tx, e := db.Begin(ctx)
	if e != nil {
		fail(w, 500, "Transaction failed")
		return
	}
	defer tx.Rollback(ctx)
	var drop string
	if tx.QueryRow(ctx, `SELECT o.drop_id FROM orders o JOIN order_access a ON a.order_id=o.id WHERE o.id=$1 AND a.token_hash=$2 AND a.expires>now()`, r.PathValue("id"), hash(token)).Scan(&drop) != nil {
		fail(w, 404, "Reservation unavailable")
		return
	}
	if _, e = tx.Exec(ctx, "SELECT id FROM drops WHERE id=$1 FOR UPDATE", drop); e != nil {
		fail(w, 500, "Lock failed")
		return
	}
	var status, email, seller string
	var amount int64
	var expires time.Time
	if tx.QueryRow(ctx, `SELECT o.status,o.email,o.total,o.expires,coalesce(b.stripe_account,'') FROM orders o JOIN drops d ON d.id=o.drop_id JOIN bakeries b ON b.id=d.bakery_id WHERE o.id=$1 FOR UPDATE OF o`, r.PathValue("id")).Scan(&status, &email, &amount, &expires, &seller) != nil || status != "reserved" || !time.Now().Before(expires) || seller == "" {
		fail(w, 409, "Reservation or seller unavailable")
		return
	}
	var url string
	if tx.QueryRow(ctx, "SELECT checkout_url FROM payments WHERE order_id=$1", r.PathValue("id")).Scan(&url) == nil {
		reply(w, 200, map[string]string{"url": url})
		return
	}
	// A waitlist offer has a short acceptance window. Extend its hold only after acceptance.
	if time.Until(expires) < 35*time.Minute {
		expires = time.Now().UTC().Truncate(time.Second).Add(40 * time.Minute)
		if _, e = tx.Exec(ctx, "UPDATE orders SET expires=$1 WHERE id=$2", expires, r.PathValue("id")); e != nil {
			fail(w, 500, "Hold extension failed")
			return
		}
	}
	fee := int64(0)
	if raw := os.Getenv("MARKETPLACE_FEE_BPS"); raw != "" {
		var err error
		fee, err = strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fail(w, 500, "Invalid fee configuration")
			return
		}
	}
	if fee < 0 || fee > 10000 {
		fail(w, 500, "Invalid fee configuration")
		return
	}
	session, url, e := integrations.NewConnect(key).Checkout(ctx, r.PathValue("id"), seller, "PorchLoaf preorder", email, publicURL()+"/order/"+r.PathValue("id"), publicURL()+"/order/"+r.PathValue("id"), amount, 1, amount*fee/10000, expires.Add(-5*time.Minute))
	if e != nil {
		fail(w, 502, "Stripe checkout failed")
		return
	}
	_, e = tx.Exec(ctx, "INSERT INTO payments(order_id,checkout_id,status,amount,checkout_url) VALUES($1,$2,'pending',$3,$4)", r.PathValue("id"), session, amount, url)
	if e != nil || tx.Commit(ctx) != nil {
		fail(w, 500, "Checkout recording failed")
		return
	}
	reply(w, 200, map[string]string{"url": url})
}
func ProcessRefunds(ctx context.Context, db *pgxpool.Pool) error {
	key := os.Getenv("STRIPE_SECRET_KEY")
	if key == "" {
		return nil
	}
	rows, e := db.Query(ctx, "SELECT order_id,intent_id FROM refunds WHERE status='pending' LIMIT 20")
	if e != nil {
		return e
	}
	type refund struct{ order, intent string }
	var list []refund
	for rows.Next() {
		var v refund
		if rows.Scan(&v.order, &v.intent) == nil {
			list = append(list, v)
		}
	}
	rows.Close()
	for _, v := range list {
		if integrations.NewConnect(key).Refund(ctx, v.intent, v.order) == nil {
			db.Exec(ctx, "UPDATE refunds SET status='submitted' WHERE order_id=$1", v.order)
		}
	}
	return nil
}
