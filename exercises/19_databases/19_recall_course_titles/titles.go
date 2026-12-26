// I AM NOT DONE

// A course catalogue page lists every course title, alphabetically. Titles
// reads the count first so it can size the result up front. The page shows
// a block of empty titles above the real ones, as many as there are
// courses.
//
// Done when: Titles returns the titles of the courses table in ascending
// order, exactly one per row and no blank extras, and an empty slice for
// an empty table.
package titles

import (
	"context"
	"database/sql"
	"fmt"
)

// Titles returns every course title, ordered by title.
func Titles(ctx context.Context, db *sql.DB) ([]string, error) {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM courses`).Scan(&n); err != nil {
		return nil, fmt.Errorf("count courses: %w", err)
	}

	rows, err := db.QueryContext(ctx, `SELECT title FROM courses ORDER BY title`)
	if err != nil {
		return nil, fmt.Errorf("list courses: %w", err)
	}
	defer rows.Close()

	out := make([]string, n)
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, fmt.Errorf("scan course: %w", err)
		}
		out = append(out, title)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list courses: %w", err)
	}
	return out, nil
}
