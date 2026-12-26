// Sound: looks at the index right after ADD COLUMN, in the same short transaction.

package busyorders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate gives the table orders the column channel and the index orders_digits.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	var exists, valid bool
	if err := addChannel(ctx, pool, &exists, &valid); err != nil {
		return fmt.Errorf("add the column channel: %w", err)
	}
	if err := buildIndex(ctx, pool, exists, valid); err != nil {
		return fmt.Errorf("build the index orders_digits: %w", err)
	}
	return nil
}

// addChannel needs the table for itself, but only for a moment. While it waits for that,
// everybody who comes later waits behind it. So it gives up soon, lets them
// through and tries again.
func addChannel(ctx context.Context, pool *pgxpool.Pool, exists, valid *bool) error {
	for {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '500ms'"); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "ALTER TABLE orders ADD COLUMN IF NOT EXISTS channel text NOT NULL DEFAULT 'shop'"); err != nil {
				return err
			}
			return tx.QueryRow(ctx, "SELECT count(*) > 0, coalesce(bool_and(indisvalid), false) FROM pg_index WHERE indexrelid = to_regclass('orders_digits')").Scan(exists, valid)
		})
		if refusal, ok := errors.AsType[*pgconn.PgError](err); !ok || refusal.Code != "55P03" {
			return err
		}
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// buildIndex lets others write meanwhile. CONCURRENTLY does not work in a transaction. If an
// earlier run was stopped, its index is there and not valid.
func buildIndex(ctx context.Context, pool *pgxpool.Pool, exists, valid bool) error {
	if valid {
		return nil
	}
	if exists {
		if _, err := pool.Exec(ctx, "DROP INDEX CONCURRENTLY orders_digits"); err != nil {
			return err
		}
	}
	_, err := pool.Exec(ctx, "CREATE INDEX CONCURRENTLY orders_digits ON orders (digits(phone))")
	return err
}
