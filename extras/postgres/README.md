# The extra pack postgres

Five exercises on what changes when your database is a server that many programs use at the
same time. They build on chapter 19 of the core, which uses SQLite. Set the pack up with
`go run ./cmd/golings setup postgres`, and start with `go run ./cmd/golings watch postgres`.

Every test makes tables of its own in the server of this pack and removes them again. If
the server is not running, for example after a restart of the computer, the runner says so.
The same setup command starts it.

The tests of 04_busy_orders let customers wait for real, so a failing run takes about 20 seconds.

The server of this pack is set to write little to the disk: `fsync = off`, `full_page_writes = off` and a
few more, all in `.golings/extras/postgres/server/data/postgresql.conf`. That is right only for data that
nobody needs. Never copy these settings to a real database: a power cut can break it for good. If that happens here, the server
does not start, or tests fail with odd errors about files. Then start over with
`go run ./cmd/golings setup postgres --remove`.

| Exercise | What it is about |
| --- | --- |
| 01_port_from_sqlite | code for SQLite that moves to Postgres |
| 02_club_import | a list with a few bad rows |
| 03_last_lifeguard | two transactions that are each right alone |
| 04_busy_orders | changing a table while customers use it |
| 05_parcel_lists | finding out why a query is slow |

Below is what the exercises need. Read a section when an exercise sends you there.

## pgx and the pool

`database/sql` works with Postgres too. These exercises use pgx through its own interface,
which knows more about Postgres. The names are nearly the same:

```go
pool, err := pgxpool.New(ctx, "postgres://user:password@localhost:5432/shop")
defer pool.Close()

tag, err := pool.Exec(ctx, "UPDATE books SET cents = $1 WHERE id = $2", 800, 7)
changed := tag.RowsAffected()

err = pool.QueryRow(ctx, "SELECT title FROM books WHERE id = $1", 7).Scan(&title)
// no such row: errors.Is(err, pgx.ErrNoRows)

rows, err := pool.Query(ctx, "SELECT id, title FROM books")
books, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Book]) // reads all, closes rows, returns every error

tx, err := pool.Begin(ctx)
defer tx.Rollback(ctx) // does nothing after a commit
err = tx.Commit(ctx)
```

- A program makes one pool when it starts and shares it. Each connection is a process in the
  server, so a pool has a limit: `pool_max_conns` in the address, or else 4 or the number of
  processors, whichever is more. Whoever comes when all are in use waits.
- `pool.Acquire(ctx)` lends you one connection for several statements. Give it back with
  `conn.Release()`. Two calls on the pool may use two different connections.
- `pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { ... })` commits when the function
  returns nil and rolls back otherwise. `pgx.BeginTxFunc` takes options as well.
- `tx.Begin(ctx)` on a transaction sets a savepoint. The Rollback of the inner one goes back only to there.
- An error of the server is a `*pgconn.PgError`. `Code` has five characters, and the first two
  are the class. Class 23 means that a constraint refused the row, and `ConstraintName` says
  which one. `23505` is a UNIQUE constraint. For `NOT NULL`, Postgres 17 names only the column. The
  [list of codes](https://www.postgresql.org/docs/current/errcodes-appendix.html) has the rest.

## What is different from SQLite

| | SQLite | Postgres |
| --- | --- | --- |
| Placeholders | `?` | `$1`, `$2`. One number can stand in several places |
| Types | a column takes nearly every value | a value of the wrong type is an error |
| The new id | `LastInsertId` | `INSERT ... RETURNING id` gives back a row, like a SELECT |
| Time | text or a number | `timestamptz` is a moment, exact to a microsecond. It keeps no time zone |
| A list in one value | text that you split | `text[]`, `bigint[]`. pgx turns a slice into one and back, and a nil slice into NULL |
| Is it in a list? | `id IN (?, ?, ?)` | also `id = ANY($1)`, where `$1` is an array |
| Writers | one at a time | many at a time |

One statement can have at most 65,535 placeholders.

## Isolation

Transactions run at the same time, and the isolation level says how much they notice of each
other:

- **Read committed** is what you get if you ask for nothing. Each statement sees everything
  that is committed when the statement starts. Two SELECTs in one transaction can differ.
- **Repeatable read**: the whole transaction sees the database as it was at its first
  statement. If somebody else changed a row in between, changing it too is an error.
- **Serializable**: the result has to be one that is also possible when the transactions run
  one after another. If Postgres cannot promise that, it stops one of them with the code
  `40001`. This works only between transactions that all use this level.

You ask for a level with `pgx.TxOptions{IsoLevel: pgx.Serializable}`. An error `40001` can come
from any statement, and from the commit too. It is no fault in your code. Nothing of the
transaction is kept, and what it has read may be old, so it has to run again from the start.
The same goes for `40P01`, a deadlock: two transactions wait for each other, and Postgres
stops one of them.

`SELECT ... FOR UPDATE` locks the rows that it reads. Others who want to change or lock them
wait until the transaction ends.

## Changing a busy table

A statement that changes a table takes a lock on it, and holds it until its transaction ends:

| Statement | Meanwhile others can |
| --- | --- |
| most forms of `ALTER TABLE` | not even read |
| `CREATE INDEX` | read, not write |
| `CREATE INDEX CONCURRENTLY` | read and write |
| `DROP INDEX` | not even read |
| `DROP INDEX CONCURRENTLY` | read and write |

- The queue counts too. An `ALTER TABLE` that waits for one long SELECT makes everybody wait
  who comes after it, also those who only want to read.
- The setting `lock_timeout` ends a statement that has waited too long for a lock, with the code
  `55P03`. `SET lock_timeout = '1s'` changes it for the connection, and `SET LOCAL` only until
  the transaction ends.
- `ADD COLUMN ... DEFAULT 'a fixed value'` does not rewrite the table, so it is quick once it has
  the lock.
- A statement with `CONCURRENTLY` works in several steps, so it refuses to run in a transaction.
  It waits for transactions that began before it, without stopping anybody. A `lock_timeout` on its connection
  ends that wait too.
  If it is stopped halfway, the index stays there and is not valid: no query uses it, but
  every write has to keep it up to date. `pg_index.indisvalid` tells you. `to_regclass('name')`
  is the id of a table or an index, or NULL when there is none.

## Reading a plan

`EXPLAIN` shows how Postgres wants to run a query. `EXPLAIN ANALYZE` runs it and shows what
happened:

```text
Limit  (cost=0.29..8.31 rows=1 width=12) (actual time=0.020..0.021 rows=1 loops=1)
  ->  Index Scan using books_title on books  (cost=0.29..8.31 rows=1 width=12) (actual time=0.019..0.020 rows=1 loops=1)
        Index Cond: (title = 'Emma'::text)
        Filter: (cents < 1000)
        Rows Removed by Filter: 3
```

- Read it from the inside out: the line that is indented most runs first and hands its rows up.
- The first pair of brackets is the guess, the second is what happened. If the two numbers of
  `rows` are far apart, Postgres decided on a wrong guess.
- `Index Cond` is what the index was asked for. `Filter` is checked afterwards, on every row
  that was read, and `Rows Removed by Filter` counts the rows that were read for nothing.
- `Seq Scan` reads the whole table. For a small table, or when most rows are wanted, that is
  the right thing to do.
- `EXPLAIN ANALYZE` really runs the statement. Put an UPDATE in a transaction that you roll back.
