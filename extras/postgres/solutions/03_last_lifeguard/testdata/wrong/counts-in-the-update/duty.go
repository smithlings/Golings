// Wrong: counts and writes in one statement. The other one still writes another row.

package lifeguard

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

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
	tx, err := pool.Begin(ctx)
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
	tag, err := tx.Exec(ctx, `
		UPDATE duty SET coming = false
		WHERE day = $1 AND guard = $2 AND (SELECT count(*) FROM duty WHERE day = $1 AND coming) > 1`, day, guard)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLast
	}
	return tx.Commit(ctx)
}
