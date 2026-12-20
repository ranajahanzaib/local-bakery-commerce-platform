CREATE TABLE IF NOT EXISTS bakery_memberships (
 bakery_id text REFERENCES bakeries(id),user_id text REFERENCES users(id),
 role text NOT NULL CHECK(role='staff'),PRIMARY KEY(bakery_id,user_id)
);
