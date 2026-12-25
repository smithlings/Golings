Hints for this exercise, from far to near. Take one at a time.

## Is the database really there?
Open returns a handle, but the test wants one that has answered. Look at what
the header says sql.Open does and does not do.

## sql.Open only looks up the driver
It never connects, so a bad DSN would go unnoticed until the first query.
The driver has to be there first: `import _ "modernc.org/sqlite"`, just as the
header does it for pgx. db.PingContext makes a real round trip and fails if the
database is not reachable.

## Ping, and close on failure
After sql.Open succeeds, call PingContext with ctx. If it fails, close db so
nothing leaks, and return the ping error.
