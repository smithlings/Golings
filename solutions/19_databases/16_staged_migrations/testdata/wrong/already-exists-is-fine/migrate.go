// Wrong: runs all steps at each start and passes over "already exists" and "duplicate column". A step that changes prices fails with neither, and runs again.

package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Step is one change to the database.
type Step struct {
	Number int
	SQL    string
}

func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	for _, s := range steps {
		_, err := db.ExecContext(ctx, s.SQL)
		if err != nil && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate column")) {
			continue
		}
		if err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}
