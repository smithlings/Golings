// QueryContext returns *sql.Rows, a cursor that holds a database
// connection until it is closed. Reading every row closes it for you. An
// early return or break does not, and the connection leaks. With a small
// pool, the next query then waits forever.
//
// So every path out of a function that queries has to release the rows,
// however the loop ends.
//
// rows.Next returns false both at the end and on an error. Only rows.Err
// tells the two apart.
//
// Done when:
//
//   - TitlesWithinBudget returns the titles that fit the budget, in id order.
//   - No connection is still in use after it returns, even when it stops
//     early.
//   - An error while reading the rows is returned, not taken for the end of
//     the list.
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
	defer rows.Close()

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
	return titles, rows.Err()
}
