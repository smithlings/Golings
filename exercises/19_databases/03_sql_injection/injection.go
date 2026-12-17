// I AM NOT DONE

// Never build SQL by gluing user input into the query string. A name like
//
//	' OR '1'='1
//
// turns `WHERE name = '...'` into a condition that is always true, and the
// query returns every row. This is called SQL injection.
//
// Pass values as arguments instead. The driver sends them separately from
// the SQL text, so they can never change the query's shape:
//
//	db.QueryContext(ctx, "SELECT id FROM orders WHERE customer = ?", customer)
//
// SQLite and MySQL use ?, and Postgres uses $1, $2. Building the query with
// fmt.Sprintf is as unsafe as using +, and so is escaping quotes by hand.
//
// TODO:
//  1. Run the exercise and see the attack return every student's email.
//  2. Rewrite the query with a ? placeholder and pass name as an argument.
//
// Ask yourself: Which input would change the shape of the query if you built it
// with +?
package injection

import (
	"context"
	"database/sql"
)

// EmailsByName returns the email of every student with exactly this name.
func EmailsByName(ctx context.Context, db *sql.DB, name string) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT email FROM students WHERE name = '"+name+"' ORDER BY email")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		emails = append(emails, email)
	}
	return emails, rows.Err()
}
