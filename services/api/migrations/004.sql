CREATE TABLE IF NOT EXISTS order_access (
 token_hash text PRIMARY KEY, order_id text NOT NULL REFERENCES orders(id),
 expires timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS order_access_order ON order_access(order_id);
