// Wrong: returns nil when the other server was faster at one step. The steps after it may still be missing.

package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type Step struct {
	Number int
	SQL    string
}

// Migrate runs the steps on db.
func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	if _, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS steps_done (number INTEGER PRIMARY KEY)"); err != nil {
		return fmt.Errorf("list of steps: %w", err)
	}
	for _, s := range steps {
		if err := one(ctx, db, s); err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed: steps_done") {
				return nil
			}
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}

func one(ctx context.Context, db *sql.DB, s Step) error {
	var done bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM steps_done WHERE number = ?)", s.Number).Scan(&done); err != nil {
		return err
	}
	if done {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "INSERT INTO steps_done VALUES (?)", s.Number); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.SQL); err != nil {
		return err
	}
	return tx.Commit()
}
