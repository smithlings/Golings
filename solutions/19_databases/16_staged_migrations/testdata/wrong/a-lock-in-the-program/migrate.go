// Wrong: a mutex keeps out other goroutines, and the second server is another program.

package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

// Step is one change to the database.
type Step struct {
	Number int
	SQL    string
}

var mu sync.Mutex

// Migrate runs the steps on db that it has not had yet.
func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	mu.Lock()
	defer mu.Unlock()
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_steps (number INTEGER PRIMARY KEY)")
	if err != nil {
		return fmt.Errorf("create schema_steps: %w", err)
	}
	for _, s := range steps {
		var done bool
		err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_steps WHERE number = ?)", s.Number).Scan(&done)
		if err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
		if done {
			continue
		}
		if err := run(ctx, db, s); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}

// run does one step and remembers it. Both happen, or neither.
func run(ctx context.Context, db *sql.DB, s Step) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, s.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_steps VALUES (?)", s.Number); err != nil {
		return err
	}
	return tx.Commit()
}
