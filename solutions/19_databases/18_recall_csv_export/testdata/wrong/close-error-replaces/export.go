// Wrong: a failing close replaces the query or write error instead of joining it.

package csvexport

import (
	"context"
	"database/sql"
	"fmt"
	"io"
)

func Export(ctx context.Context, db *sql.DB, w io.WriteCloser) (err error) {
	defer func() {
		if cerr := w.Close(); cerr != nil {
			err = cerr
		}
	}()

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
