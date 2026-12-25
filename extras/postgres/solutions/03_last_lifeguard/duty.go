// A swimming pool may open only with a lifeguard. Guards who feel ill sign off in the app, and
// the app says no to the last one. One Saturday in July, two guards signed off at nearly the same
// moment, and both were told that it is fine. Nobody was there.
//
// The code below is careful: it counts and writes in one transaction. The table, as the
// tests create it:
//
//	CREATE TABLE duty (
//		day    date NOT NULL,
//		guard  text NOT NULL,
//		coming boolean NOT NULL DEFAULT true,
//		PRIMARY KEY (day, guard)
//	);
//
// In 19_databases/13_last_seat two customers wanted the same row, and SQLite lets one connection
// write at a time. Postgres lets both write, and here they do not even touch the same row.
// The README of the pack explains what a transaction sees of others, in the section
// "Isolation" (extras/postgres/README.md).
//
// Ask yourself: Which of the two transactions does something wrong?
//
// Done when: SignOff takes a guard off the list of a day, and every day keeps at least one guard who
// is coming, also when several programs call SignOff at the same time.
//
//   - It returns ErrLast when nobody else is coming that day, and ErrNotOnDuty when this guard is
//     not coming that day anyway.
//   - When Postgres stops the transaction with 40001 or 40P01, SignOff tries again until it is
//     decided or ctx ends. The caller does not get these two errors.
//   - Any other error is returned after one try.
//   - When ctx ends, the error wraps ctx.Err(). No connection stays in use.
//
// A short pause before each new try is a good habit. The tests do not check it.
package lifeguard

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrLast means that without this guard nobody would be there.
	ErrLast = errors.New("the last lifeguard cannot sign off")
	// ErrNotOnDuty means that the guard is not coming that day anyway.
	ErrNotOnDuty = errors.New("not on duty that day")
)

// SignOff takes a guard off the list of a day such as 2026-07-04. It tries until ctx ends.
func SignOff(ctx context.Context, pool *pgxpool.Pool, day, guard string) error {
	pause := 2 * time.Millisecond
	for {
		err := trySignOff(ctx, pool, day, guard)
		if err == nil {
			return nil
		}
		if !again(err) {
			return fmt.Errorf("sign off %s on %s: %w", guard, day, err)
		}
		// A random part keeps two programs from meeting again and again.
		select {
		case <-time.After(pause/2 + rand.N(pause)):
		case <-ctx.Done():
			return fmt.Errorf("sign off %s on %s: %w (last error: %v)", guard, day, ctx.Err(), err)
		}
		pause = min(2*pause, 200*time.Millisecond)
	}
}

// again reports whether Postgres stopped the transaction only because of others.
func again(err error) bool {
	stopped, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (stopped.Code == "40001" || stopped.Code == "40P01")
}

func trySignOff(ctx context.Context, pool *pgxpool.Pool, day, guard string) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var self, others int // FILTER counts only the rows that meet the condition
	err = tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE guard = $2), count(*) FILTER (WHERE guard <> $2)
		FROM duty WHERE day = $1 AND coming`, day, guard).Scan(&self, &others)
	if err != nil {
		return err
	}
	if self == 0 {
		return ErrNotOnDuty
	}
	if others == 0 {
		return ErrLast
	}
	if _, err := tx.Exec(ctx, "UPDATE duty SET coming = false WHERE day = $1 AND guard = $2", day, guard); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
