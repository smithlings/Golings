// Sound: the pause doubles each time, from 10 ms, without a random part and without a limit.

package lifeguard

import (
	"context"
	"errors"
	"fmt"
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
	pause := 10 * time.Millisecond
	for {
		err := trySignOff(ctx, pool, day, guard)
		if err == nil {
			return nil
		}
		if !again(err) {
			return fmt.Errorf("sign off %s on %s: %w", guard, day, err)
		}
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return fmt.Errorf("sign off %s on %s: %w (last error: %v)", guard, day, ctx.Err(), err)
		}
		pause *= 2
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
