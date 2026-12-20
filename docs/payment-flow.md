# Payment flow

Demo mode confirms reservations without moving money. Outside demo mode Stripe Connect creates hosted destination-charge checkout sessions. Reservations are held during checkout; signed webhooks confirm valid holds or queue refunds for late payments. Event IDs are deduplicated. Refund requests use Stripe idempotency keys and a background worker. Configure and test Stripe credentials, connected accounts and webhook delivery before live use.
