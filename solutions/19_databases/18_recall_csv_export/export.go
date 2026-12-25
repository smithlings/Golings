// This exports the courses table as one "title,hours" line each to a
// destination such as an upload to object storage. The upload buffers what
// it is given and only sends it when it is closed. An idea from an earlier
// chapter is wrong in this code.
//
// Done when:
//
//   - Export reads the courses ordered by title and writes a line for each to
//     w.
//   - It closes w on every path.
//   - It returns nil on success, and the error from closing when only that
//     fails.
//   - When a query or write fails and closing fails too, it returns both
//     errors.
package csvexport

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
)

func Export(ctx context.Context, db *sql.DB, w io.WriteCloser) (err error) {
	defer func() { err = errors.Join(err, w.Close()) }()

	rows, err := db.QueryContext(ctx, `SELECT title, hours FROM courses ORDER BY title`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var title string
		var hours int
		if err := rows.Scan(&title, &hours); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s,%d\n", title, hours); err != nil {
			return err
		}
	}
	return rows.Err()
}
