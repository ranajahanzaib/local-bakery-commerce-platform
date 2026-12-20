CREATE TABLE IF NOT EXISTS bake_schedules (
 id text PRIMARY KEY,bakery_id text NOT NULL REFERENCES bakeries(id),template jsonb NOT NULL,
 weeks integer NOT NULL CHECK(weeks BETWEEN 1 AND 12),created timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE drops ADD COLUMN IF NOT EXISTS schedule_id text REFERENCES bake_schedules(id);
