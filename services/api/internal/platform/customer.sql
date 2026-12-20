ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_user_id text REFERENCES users(id) ON DELETE SET NULL;
CREATE TABLE IF NOT EXISTS favorites(user_id text REFERENCES users(id) ON DELETE CASCADE,bakery_id text REFERENCES bakeries(id),PRIMARY KEY(user_id,bakery_id));
CREATE TABLE IF NOT EXISTS reviews(id text PRIMARY KEY,order_id text UNIQUE REFERENCES orders(id),bakery_id text REFERENCES bakeries(id),rating integer CHECK(rating BETWEEN 1 AND 5),body text NOT NULL,created timestamptz DEFAULT now());
