// Wrong: a read that fails half way looks like the end of the list.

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
	return titles, nil
}
