// A repair cafe keeps a list of what people bring in. It lived in SQLite. Now there is a
// second desk, and the list moves to a Postgres server that both desks use. A colleague has
// changed the driver and has asked for the highest id, because pgx has no LastInsertId. The
// rest is still the code for SQLite: it writes the parts as one text with commas and the time
// as a text.
//
// Postgres has other placeholders and is stricter about types. It also does work that the
// program had to do before. The README of the pack has a table of the differences and shows
// the names of pgx (extras/postgres/README.md).
//
// The table, as the tests create it:
//
//	CREATE TABLE repairs (
//		id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
//		item    text        NOT NULL,
//		parts   text[]      NOT NULL,
//		brought timestamptz NOT NULL
//	);
//
// Ask yourself: What can the other desk do between two statements of this one?
//
// Done when:
//
//   - Add stores a repair and returns its id, also when the other desk adds one at the same
//     moment.
//   - Find returns each Repair whose id is in the list once, the oldest first and then by id. An
//     id that does not exist is left out. The list can be empty, and it can have 70,000 ids.
//   - A Repair comes back as it was stored: the same parts, also when one has a comma in it,
//     and the same moment, to the microsecond. No parts, nil or empty, stay no parts.
//   - An error of the database is returned.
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
	err := pool.QueryRow(ctx, "INSERT INTO repairs (item, parts, brought) VALUES ($1, $2, $3) RETURNING id",
		item, parts, brought).Scan(&id)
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
