ALTER TABLE orders ADD COLUMN IF NOT EXISTS fulfillment text NOT NULL DEFAULT 'pending'
 CHECK(fulfillment IN ('pending','preparing','ready','collected','no_show'));
