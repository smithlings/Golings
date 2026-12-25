// Sound: the index comes first and is repaired with REINDEX. The setting is put back by hand.

package busyorders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate gives the table orders the column channel and the index orders_digits.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if err := buildIndex(ctx, pool); err != nil {
		return fmt.Errorf("build the index orders_digits: %w", err)
	}
	if err := addChannel(ctx, pool); err != nil {
		return fmt.Errorf("add the column channel: %w", err)
	}
	return nil
}

// addChannel needs the table for itself, but only for a moment. While it waits for that,
// everybody who comes later waits behind it. So it gives up soon, lets them
// through and tries again.
func addChannel(ctx context.Context, pool *pgxpool.Pool) error {
	for {
		err := pool.AcquireFunc(ctx, func(conn *pgxpool.Conn) error {
			if _, err := conn.Exec(ctx, "SET lock_timeout = '1s'"); err != nil {
				return err
			}
			_, err := conn.Exec(ctx, "ALTER TABLE orders ADD COLUMN IF NOT EXISTS channel text NOT NULL DEFAULT 'shop'")
			if _, reset := conn.Exec(ctx, "RESET lock_timeout"); err == nil {
				err = reset
			}
			return err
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
func buildIndex(ctx context.Context, pool *pgxpool.Pool) error {
	var exists, valid bool
	err := pool.QueryRow(ctx, "SELECT count(*) > 0, coalesce(bool_and(indisvalid), false) FROM pg_index WHERE indexrelid = to_regclass('orders_digits')").Scan(&exists, &valid)
	if err != nil || valid {
		return err
	}
	if exists {
		_, err := pool.Exec(ctx, "REINDEX INDEX CONCURRENTLY orders_digits")
		return err
	}
	_, err = pool.Exec(ctx, "CREATE INDEX CONCURRENTLY orders_digits ON orders (digits(phone))")
	return err
}
