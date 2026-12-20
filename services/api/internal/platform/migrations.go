package platform

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// migrate applies immutable, ordered schema changes under a transaction lock.
func migrate(ctx context.Context, db *pgxpool.Pool) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(73629104)"); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version integer PRIMARY KEY,applied timestamptz NOT NULL DEFAULT now())"); e != nil {
		return e
	}
	scripts := []string{schema, notificationSchema, complianceSchema, accessSchema, paymentSchema, analyticsSchema, marketSchema, customerSchema, rulesSchema, scheduleSchema, membershipSchema, fulfillmentSchema, waitlistSchema, moderationSchema}
	for i, sql := range scripts {
		var applied bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)", i+1).Scan(&applied); e != nil {
			return e
		}
		if applied {
			continue
		}
		if _, e = tx.Exec(ctx, sql); e != nil {
			return fmt.Errorf("migration %d: %w", i+1, e)
		}
		if _, e = tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES($1)", i+1); e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
