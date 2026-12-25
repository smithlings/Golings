// Wrong: a variable remembers which steps ran. It is gone after a restart, and it knows nothing of other databases.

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

var ran = map[int]bool{}

func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	for _, s := range steps {
		if ran[s.Number] {
			continue
		}
		if _, err := db.ExecContext(ctx, s.SQL); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
		ran[s.Number] = true
	}
	return nil
}
