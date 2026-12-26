// Sound: asks for the last number of its own connection, in one transaction, and joins the list as a table.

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
	var id int64
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO repairs (item, parts, brought) VALUES ($1, coalesce($2, '{}'::text[]), $3)", item, parts, brought)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SELECT currval(pg_get_serial_sequence('repairs', 'id'))").Scan(&id)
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
	rows, _ := pool.Query(ctx, "SELECT id, item, parts, brought FROM repairs JOIN (SELECT DISTINCT unnest($1::bigint[]) AS id) wanted USING (id) ORDER BY brought, id", ids)
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Repair])
	if err != nil {
		return nil, fmt.Errorf("find repairs: %w", err)
	}
	return found, nil
}
