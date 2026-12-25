// Wrong: runs the step and writes it down in two statements of their own. This is enough for stage 1.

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
	for _, s := range steps {
		var done bool
		err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_steps WHERE number = ?)", s.Number).Scan(&done)
		if err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
		if done {
			continue
		}
		if _, err := db.ExecContext(ctx, s.SQL); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO schema_steps VALUES (?)", s.Number); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}
