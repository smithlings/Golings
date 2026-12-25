// Wrong: when the query and the close fail, only the close error comes back.

package csvexport

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
)

func Export(ctx context.Context, db *sql.DB, w io.WriteCloser) (err error) {
	rows, err := db.QueryContext(ctx, `SELECT title, hours FROM courses ORDER BY title`)
	if err != nil {
		if cerr := w.Close(); cerr != nil {
			return cerr
		}
		return err
	}
	defer rows.Close()
	defer func() { err = errors.Join(err, w.Close()) }()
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
