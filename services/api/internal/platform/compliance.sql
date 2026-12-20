CREATE TABLE IF NOT EXISTS compliance_assessments(
 id text PRIMARY KEY,product_id text NOT NULL REFERENCES products(id),pack_version text NOT NULL,
 evidence jsonb NOT NULL,result jsonb NOT NULL,status text NOT NULL,created timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS assessment_product_time ON compliance_assessments(product_id,created DESC);
