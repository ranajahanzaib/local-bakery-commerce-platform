CREATE TABLE IF NOT EXISTS external_income_entries (
 id text PRIMARY KEY,bakery_id text NOT NULL REFERENCES bakeries(id),year integer NOT NULL,
 amount bigint NOT NULL CHECK(amount>=0),note text NOT NULL,created timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS audit_events (
 id text PRIMARY KEY,user_id text REFERENCES users(id),action text NOT NULL,resource text NOT NULL,
 created timestamptz NOT NULL DEFAULT now()
);
