// I AM NOT DONE

// Never build SQL by gluing user input into the query string. A name like
//
//	' OR '1'='1
//
// turns `WHERE name = '...'` into a condition that is always true, and the
// query returns every row. This is called SQL injection.
//
// The driver can carry values separately from the SQL text, so they can
// never change the query's shape (the example in the last exercise did
// this with id). Building the query with fmt.Sprintf is as unsafe as using
// +, and so is escaping quotes by hand. Placeholder style differs by
// database: SQLite and MySQL use ?, and Postgres uses $1, $2.
//
// Ask yourself: Which input would change the shape of the query if you built it
// with +?
//
// Done when: EmailsByName returns the emails of students with exactly that
// name, including names with a quote such as O'Brien, and an attack string
// matches no one.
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
