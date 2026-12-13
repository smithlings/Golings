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
// TODO:
//  1. Run the exercise: the error says the driver is unknown.
//  2. Blank-import modernc.org/sqlite so that "sqlite" is registered.
//  3. Make Open ping the database and return the ping error, closing db if
//     the ping fails.
package opendriver

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

// Open opens an in-memory SQLite database and checks that it answers.
func Open(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
