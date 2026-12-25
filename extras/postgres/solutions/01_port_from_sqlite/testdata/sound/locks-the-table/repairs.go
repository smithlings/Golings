// Sound: locks the table, so that the highest id is its own.

package repairs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repair is one thing that somebody brought in.
type Repair struct {
	ID      int64
	Item    string
	Parts   []string // what has to be ordered
	Brought time.Time
}

// Add stores a repair and returns its id.
func Add(ctx context.Context, pool *pgxpool.Pool, item string, parts []string, brought time.Time) (int64, error) {
	if parts == nil {
		parts = []string{} // pgx turns nil into NULL
	}
	var id int64
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE repairs"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO repairs (item, parts, brought) VALUES ($1, $2, $3)", item, parts, brought); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SELECT max(id) FROM repairs").Scan(&id)
	})
	if err != nil {
		return 0, fmt.Errorf("add %q: %w", item, err)
	}
	return id, nil
}

// Find returns the repairs with these ids, the oldest first.
func Find(ctx context.Context, pool *pgxpool.Pool, ids []int64) ([]Repair, error) {
	// The list is one value, so the SQL is the same for every length. CollectRows
	// also returns the error of Query.
	rows, _ := pool.Query(ctx, "SELECT id, item, parts, brought FROM repairs WHERE id = ANY($1) ORDER BY brought, id", ids)
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Repair])
	if err != nil {
		return nil, fmt.Errorf("find repairs: %w", err)
	}
	return found, nil
}
