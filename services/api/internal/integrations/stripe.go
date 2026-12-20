package integrations

import (
	"context"
	"time"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

// VerifyStripeEvent validates the raw request body before any event is processed.
func VerifyStripeEvent(body []byte, signature, secret string) (stripe.Event, error) {
	return webhook.ConstructEvent(body, signature, secret)
}

// Connect wraps Stripe's hosted onboarding and destination-charge checkout APIs.
// Callers must reconcile signed webhooks with reservations before enabling checkout.
type Connect struct{ client *stripe.Client }

func NewConnect(secret string) *Connect { return &Connect{client: stripe.NewClient(secret)} }
func (c *Connect) CreateSeller(ctx context.Context, email string) (string, error) {
	account, e := c.client.V1Accounts.Create(ctx, &stripe.AccountCreateParams{Type: stripe.String("express"), Email: stripe.String(email)})
	if e != nil {
		return "", e
	}
	return account.ID, nil
}
func (c *Connect) OnboardingLink(ctx context.Context, account, returnURL, refreshURL string) (string, error) {
	link, e := c.client.V1AccountLinks.Create(ctx, &stripe.AccountLinkCreateParams{Account: stripe.String(account), Type: stripe.String("account_onboarding"), ReturnURL: stripe.String(returnURL), RefreshURL: stripe.String(refreshURL)})
	if e != nil {
		return "", e
	}
	return link.URL, nil
}
func (c *Connect) Checkout(ctx context.Context, orderID, seller, name, email, successURL, cancelURL string, unitPrice, quantity, fee int64, expires time.Time) (string, string, error) {
	params := &stripe.CheckoutSessionCreateParams{
		ExpiresAt: stripe.Int64(expires.Unix()),
		Mode:      stripe.String("payment"), ClientReferenceID: stripe.String(orderID), CustomerEmail: stripe.String(email),
		SuccessURL: stripe.String(successURL), CancelURL: stripe.String(cancelURL),
		PaymentMethodTypes: []*string{stripe.String("card")},
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{{Quantity: stripe.Int64(quantity), PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
			Currency: stripe.String("usd"), UnitAmount: stripe.Int64(unitPrice), ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(name)},
		}}},
		PaymentIntentData: &stripe.CheckoutSessionCreatePaymentIntentDataParams{ApplicationFeeAmount: stripe.Int64(fee), TransferData: &stripe.CheckoutSessionCreatePaymentIntentDataTransferDataParams{Destination: stripe.String(seller)}},
	}
	params.SetIdempotencyKey("checkout-" + orderID)
	session, e := c.client.V1CheckoutSessions.Create(ctx, params)
	if e != nil {
		return "", "", e
	}
	return session.ID, session.URL, nil
}

func (c *Connect) Refund(ctx context.Context, intent, order string) error {
	p := &stripe.RefundCreateParams{PaymentIntent: stripe.String(intent), ReverseTransfer: stripe.Bool(true), RefundApplicationFee: stripe.Bool(true)}
	p.SetIdempotencyKey("refund-" + order)
	_, e := c.client.V1Refunds.Create(ctx, p)
	return e
}
