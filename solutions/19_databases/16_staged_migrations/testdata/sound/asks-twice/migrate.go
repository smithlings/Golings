// Sound: reads all the notes once at the start, and asks again inside the transaction before a step that seems to be missing.

package migrations

import (
	"context"
	"database/sql"
	"fmt"
)

// Step is one change to the database.
type Step struct {
	Number int
	SQL    string
}

// Migrate runs the steps on db that it has not had yet.
func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_steps (number INTEGER PRIMARY KEY)")
	if err != nil {
		return fmt.Errorf("create schema_steps: %w", err)
	}
	var last sql.Null[int]
	if err := db.QueryRowContext(ctx, "SELECT MAX(number) FROM schema_steps").Scan(&last); err != nil {
		return fmt.Errorf("read schema_steps: %w", err)
	}
	for _, s := range steps {
		if s.Number <= last.V {
			continue
		}
		if err := run(ctx, db, s); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}

// run does one step and remembers it, unless the database has it already. The transaction
// holds the lock for writing, so no other server can run the step after the question.
func run(ctx context.Context, db *sql.DB, s Step) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var done bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_steps WHERE number = ?)", s.Number).Scan(&done)
	if err != nil || done {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_steps VALUES (?)", s.Number); err != nil {
		return err
	}
	return tx.Commit()
}
