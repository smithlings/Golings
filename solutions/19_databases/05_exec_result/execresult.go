// INSERT, UPDATE and DELETE return no rows, so they go through ExecContext.
// It returns an sql.Result next to the error:
//
//	res, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE expires < ?", now)
//
// The Result can report how many rows the statement changed and the id the
// database gave a new row. A statement that matches no row is not an error
// to the database, so if "no such row" matters, your code has to notice.
// (Postgres drivers do not support LastInsertId. With Postgres, write
// `INSERT ... RETURNING id` and use QueryRowContext.)
//
// Ask yourself: What does the database report for an UPDATE that matched no
// row?
//
// Done when: AddCourse returns the id of the row it inserted, and
// RenameCourse returns an error wrapping ErrCourseNotFound when no course
// has that id.
package execresult

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrCourseNotFound = errors.New("course not found")

func AddCourse(ctx context.Context, db *sql.DB, title string) (int64, error) {
	res, err := db.ExecContext(ctx, "INSERT INTO courses (title) VALUES (?)", title)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func RenameCourse(ctx context.Context, db *sql.DB, id int64, title string) error {
	res, err := db.ExecContext(ctx, "UPDATE courses SET title = ? WHERE id = ?", title, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("course %d: %w", id, ErrCourseNotFound)
	}
	return nil
}
