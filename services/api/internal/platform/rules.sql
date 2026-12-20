CREATE TABLE IF NOT EXISTS rule_packs (
 version text PRIMARY KEY,jurisdiction text NOT NULL,effective_from date NOT NULL,
 payload jsonb NOT NULL,status text NOT NULL CHECK(status IN ('draft','published')),
 reviewed_by text REFERENCES users(id),created timestamptz NOT NULL DEFAULT now()
);
