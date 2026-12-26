// QueryRowContext runs a query that returns at most one row. Errors are
// deferred until Scan, which copies the columns into your variables:
//
//	var email string
//	err := db.QueryRowContext(ctx, "SELECT email FROM users WHERE id = ?", id).Scan(&email)
//
// When no row matches, Scan reports it as an error, not as an empty
// result. The database did not fail. It answered "no such course", and
// callers want to tell that apart from a broken connection. A package
// usually reports it as its own sentinel error, so callers need not know
// which database sits behind it.
//
// Ask yourself: How does the caller tell a missing row from a broken
// connection?
//
// Done when: CourseTitle returns the title for an existing id; for a missing
// id an error that errors.Is matches to ErrCourseNotFound and that mentions
// the id; and for any other failure an error that still matches its cause
// and is not ErrCourseNotFound.
package queryrow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrCourseNotFound = errors.New("course not found")

func CourseTitle(ctx context.Context, db *sql.DB, id int64) (string, error) {
	var title string
	err := db.QueryRowContext(ctx, "SELECT title FROM courses WHERE id = ?", id).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("course %d: %w", id, ErrCourseNotFound)
	}
	if err != nil {
		return "", fmt.Errorf("course %d: %w", id, err)
	}
	return title, nil
}
