ALTER TABLE bakeries ADD COLUMN IF NOT EXISTS stripe_account text;
CREATE TABLE IF NOT EXISTS payments (
 order_id text PRIMARY KEY REFERENCES orders(id), checkout_id text UNIQUE NOT NULL,
 intent_id text, status text NOT NULL, amount bigint NOT NULL, created timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS webhook_events (
 id text PRIMARY KEY, received timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS refunds (
 order_id text PRIMARY KEY REFERENCES orders(id), intent_id text NOT NULL,
 status text NOT NULL DEFAULT 'pending', created timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE payments ADD COLUMN IF NOT EXISTS checkout_url text NOT NULL DEFAULT '';
