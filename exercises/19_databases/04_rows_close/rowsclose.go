// I AM NOT DONE

// QueryContext returns *sql.Rows, a cursor that holds a database
// connection until it is closed. Reading every row closes it for you. An
// early return or break does not, and the connection leaks. With a small
// pool, the next query then waits forever.
//
// Write it this way every time:
//
//	rows, err := db.QueryContext(ctx, query, args...)
//	if err != nil { return err }
//	defer rows.Close()
//	for rows.Next() { ... rows.Scan(...) ... }
//	return rows.Err() // an error that ended the loop early shows up here
//
// rows.Next returns false both at the end and on an error. Only rows.Err
// tells the two apart.
//
// TODO:
//  1. Run the exercise: a connection is still in use after the function
//     returns, because the loop stops early.
//  2. Close rows with defer, straight after the error check.
//  3. Return rows.Err() after the loop.
//
// Ask yourself: What holds the connection while the rows are open?
package rowsclose

import (
	"context"
	"database/sql"
)

// TitlesWithinBudget returns course titles in id order for as long as their
// running total of hours stays within budget.
func TitlesWithinBudget(ctx context.Context, db *sql.DB, budget int) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT title, hours FROM courses ORDER BY id")
	if err != nil {
		return nil, err
	}

	var titles []string
	total := 0
	for rows.Next() {
		var title string
		var hours int
		if err := rows.Scan(&title, &hours); err != nil {
			return nil, err
		}
		if total+hours > budget {
			break
		}
		total += hours
		titles = append(titles, title)
	}
	return titles, nil
}
