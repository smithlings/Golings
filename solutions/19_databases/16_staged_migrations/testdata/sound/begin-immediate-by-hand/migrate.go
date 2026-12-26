// Sound: keeps one connection and sends BEGIN IMMEDIATE, COMMIT and ROLLBACK as statements.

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
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_steps (number INTEGER PRIMARY KEY)")
	if err != nil {
		return fmt.Errorf("create schema_steps: %w", err)
	}
	for _, s := range steps {
		if err := run(ctx, conn, s); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}

func run(ctx context.Context, conn *sql.Conn, s Step) (err error) {
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			conn.ExecContext(context.WithoutCancel(ctx), "ROLLBACK")
		}
	}()
	var done bool
	err = conn.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_steps WHERE number = ?)", s.Number).Scan(&done)
	if err != nil {
		return err
	}
	if !done {
		if _, err := conn.ExecContext(ctx, s.SQL); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "INSERT INTO schema_steps VALUES (?)", s.Number); err != nil {
			return err
		}
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}
