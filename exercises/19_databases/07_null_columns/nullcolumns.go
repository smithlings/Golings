// I AM NOT DONE

// SQL NULL means "no value", and a Go string cannot hold "no value".
// Scan nullable columns into a type that can say "absent":
//
//	var nickname sql.NullString      // .Valid is false for NULL, .String holds the value
//	var nickname sql.Null[string]    // the generic form (Go 1.22): .Valid and .V
//	var nickname *string             // nil for NULL
//
// Pick the representation your API wants and convert once, at the edge.
// Here, the Course struct uses a pointer so callers can tell "no
// description" from an empty one.
//
// TODO:
//  1. Scan description into a type that accepts NULL and fill
//     Course.Description: nil for NULL, a pointer to the text otherwise.
//
// Ask yourself: How does a pointer differ from a sql.NullString for a missing
// value?
//
// Done when: A NULL description gives a nil Description, and a stored one gives
// a pointer to its text.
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
