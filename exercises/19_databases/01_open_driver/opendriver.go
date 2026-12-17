// I AM NOT DONE

// database/sql is the standard interface to SQL databases. It knows nothing
// about any one database: a driver package registers itself under a name in
// its init function, and sql.Open looks that name up.
//
//	import _ "github.com/jackc/pgx/v5/stdlib" // registers "pgx"
//	db, err := sql.Open("pgx", dsn)
//
// The blank identifier _ imports a package only for its side effect (the
// registration). The rest of the database/sql code is the same for MySQL,
// Postgres and SQLite. Only the driver import, the DSN and the placeholder
// style (? or $1) change. These exercises use modernc.org/sqlite, a pure-Go
// SQLite driver registered as "sqlite", so they run with no server.
//
// sql.Open does not connect. It only looks up the driver. Call PingContext
// to find out whether the database is reachable.
//
// Ask yourself: When does a bad DSN show up, if sql.Open does not connect?
//
// Done when: Open returns an in-memory SQLite database that has answered a
// ping (closed again if the ping fails), and SELECT 6 * 7 on it gives 42.
package opendriver

import (
	"context"
	"database/sql"
)

// Open opens an in-memory SQLite database and checks that it answers.
func Open(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	return db, nil
}
