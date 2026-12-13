// QueryRowContext runs a query that returns at most one row. Errors are
// deferred until Scan, which copies the columns into your variables:
//
//	var email string
//	err := db.QueryRowContext(ctx, "SELECT email FROM users WHERE id = ?", id).Scan(&email)
//
// When no row matches, Scan returns sql.ErrNoRows. The database did not
// fail. It answered "no such course", and callers want to tell that apart
// from a broken connection. Translate it into your own sentinel error,
// wrapped with %w, and test for it with errors.Is:
//
//	if errors.Is(err, sql.ErrNoRows) { return fmt.Errorf("user %d: %w", id, ErrNoUser) }
//
// TODO:
//  1. In CourseTitle, when Scan returns sql.ErrNoRows, return an error that
//     wraps ErrCourseNotFound and mentions the id.
//  2. Wrap any other error with context too, but keep it as it is
//     (errors.Is must still find it).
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
