// Wrong: compares the version with == only. An older program finds a database that is ahead of its list, and panics.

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

func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	for {
		more, err := next(ctx, db, steps)
		if err != nil || !more {
			return err
		}
	}
}

// next runs the first step that the database has not had, if there is one.
func next(ctx context.Context, db *sql.DB, steps []Step) (more bool, err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("migrate: %w", err)
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return false, fmt.Errorf("read the version: %w", err)
	}
	if version == len(steps) {
		return false, nil
	}
	s := steps[version]
	// A PRAGMA takes no placeholder, and the number is ours.
	if _, err := tx.ExecContext(ctx, s.SQL); err != nil {
		return false, fmt.Errorf("step %d: %w", s.Number, err)
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", s.Number)); err != nil {
		return false, fmt.Errorf("step %d: %w", s.Number, err)
	}
	return true, tx.Commit()
}
