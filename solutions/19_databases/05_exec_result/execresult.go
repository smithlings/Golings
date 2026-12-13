// INSERT, UPDATE and DELETE return no rows, so they go through ExecContext.
// It returns an sql.Result with two numbers:
//
//	res, err := db.ExecContext(ctx, "UPDATE carts SET total = ? WHERE id = ?", total, id)
//	n, err := res.RowsAffected() // how many rows the statement changed
//	id, err := res.LastInsertId() // the new row's id, after an INSERT
//
// An UPDATE that matches no row is not an error to the database. If "no
// such row" matters to your caller, check RowsAffected yourself.
// (Postgres drivers do not support LastInsertId. With Postgres, write
// `INSERT ... RETURNING id` and use QueryRowContext.)
//
// TODO:
//  1. Make AddCourse return the id of the inserted row.
//  2. Make RenameCourse return an error wrapping ErrCourseNotFound when no
//     row was updated.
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
