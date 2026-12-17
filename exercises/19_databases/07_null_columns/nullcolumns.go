// I AM NOT DONE

// SQL NULL means "no value", and a Go string cannot hold "no value".
// Scan nullable columns into a type that can say "absent":
//
//	var nickname sql.NullString      // .Valid is false for NULL, .String holds the value
//	var nickname sql.Null[string]    // the generic form (Go 1.22): .Valid and .V
//
// Scan can also fill a pointer, which it leaves nil for NULL. Pick the
// representation your API wants and convert once, at the edge. Here, the
// Course struct uses a pointer so callers can tell "no description" from an
// empty one.
//
// Ask yourself: How does a pointer differ from a sql.NullString for a missing
// value?
//
// Done when: GetCourse returns a nil Description for a NULL description, and
// a pointer to the text for a stored one, even when the text is empty.
package nullcolumns

import (
	"context"
	"database/sql"
)

type Course struct {
	Title       string
	Description *string
}

func GetCourse(ctx context.Context, db *sql.DB, id int64) (Course, error) {
	var c Course
	var description string
	err := db.QueryRowContext(ctx, "SELECT title, description FROM courses WHERE id = ?", id).
		Scan(&c.Title, &description)
	if err != nil {
		return Course{}, err
	}
	c.Description = &description
	return c, nil
}
