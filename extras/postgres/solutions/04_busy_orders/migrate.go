// A web shop takes orders day and night. The next release needs two changes to the table
// orders: a new column channel, which says where an order came from, and an index, because
// the phone desk wants to find orders by phone number. Migrate makes both changes before
// the new program starts.
//
// On a copy with a hundred rows the code below is ready at once. On the real table, with
// 40 million rows, the shop stood still for eleven minutes, and nobody could even look at an order.
// The office also has a report that reads the orders for half an hour.
//
// The table, as the tests create it, and a function that the shop already has in the database:
//
//	CREATE TABLE orders (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, phone text NOT NULL, cents int NOT NULL);
//	digits('+44 20 7946-0958') = '442079460958'
//
// The README of the pack says which statement keeps whom waiting, in the section "Changing a
// busy table" (extras/postgres/README.md).
//
// Ask yourself: Who has to wait at each moment of Migrate, and for whom?
//
// Done when: Migrate leaves the table orders with
//
//   - a column channel of type text, NOT NULL, which is 'shop' for every order that does not say
//     otherwise, old or new,
//   - a valid index orders_digits on digits(phone).
//
// And on the way there:
//
//   - While the index is built, customers can read, place and change orders.
//   - When a report reads the table for a long time, customers who come after Migrate has started
//     wait about a second at most. Migrate keeps trying until the report is over or ctx ends.
//   - Migrate can be stopped at any moment. Run again, it does the rest. When everything is
//     there, it changes nothing.
//   - It returns every other error after one try. When ctx ends, the error wraps ctx.Err().
//   - Each connection goes back to the pool with the settings it had before.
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
	if err := addChannel(ctx, pool); err != nil {
		return fmt.Errorf("add the column channel: %w", err)
	}
	if err := buildIndex(ctx, pool); err != nil {
		return fmt.Errorf("build the index orders_digits: %w", err)
	}
	return nil
}

// addChannel needs the table for itself, but only for a moment. While it waits for that,
// everybody who comes later waits behind it. So it gives up soon, lets them
// through and tries again.
func addChannel(ctx context.Context, pool *pgxpool.Pool) error {
	for {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '500ms'"); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "ALTER TABLE orders ADD COLUMN IF NOT EXISTS channel text NOT NULL DEFAULT 'shop'")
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
		if _, err := pool.Exec(ctx, "DROP INDEX CONCURRENTLY orders_digits"); err != nil {
			return err
		}
	}
	_, err = pool.Exec(ctx, "CREATE INDEX CONCURRENTLY orders_digits ON orders (digits(phone))")
	return err
}
