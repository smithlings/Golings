// The README.md of this chapter explains the SQL that you need here.
//
// database/sql is the standard interface to SQL databases. It knows nothing
// about any one database: a driver package registers itself under a name in
// its init function, and sql.Open looks that name up.
//
//	import _ "github.com/jackc/pgx/v5/stdlib" // registers "pgx"
//	db, err := sql.Open("pgx", dsn)
//
// The DSN, or data source name, says which database: an address for Postgres,
// a file for SQLite.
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
// Done when: Open returns a SQLite database for dsn that has answered a ping,
// so SELECT 6 * 7 on ":memory:" gives 42. For a dsn that cannot be opened,
// Open returns the error and a nil database, and leaves nothing running.
package opendriver

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

// Open opens the SQLite database at dsn and checks that it answers.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
