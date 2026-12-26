# Databases with database/sql

These exercises use SQLite, a database that lives in a file or in memory. Every
test makes a database of its own, so there is nothing to install or clean up.

## SQL in a few lines

A database keeps its data in tables. A table has columns, each with a name and a
type, and every row has the same columns. A program sends statements in the
language SQL, and the driver carries them to the database and brings the rows back.

```sql
CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL UNIQUE, cents INTEGER);
INSERT INTO books (title, cents) VALUES ('Emma', 900);
SELECT title, cents FROM books WHERE cents < 1000 ORDER BY title;
UPDATE books SET cents = 800 WHERE title = 'Emma';
DELETE FROM books WHERE id = 1;
```

- `CREATE TABLE` makes a table. With `IF NOT EXISTS` after it, it does nothing
  when the table is there already.
- `INSERT` adds a row.
- `SELECT` reads rows. `ORDER BY` sorts them, and `DESC` turns the order round.
- `UPDATE` changes rows, and `DELETE` removes them.
- `ALTER TABLE` changes a table that is there: `ALTER TABLE books ADD COLUMN pages
  INTEGER`, or `RENAME COLUMN pages TO sheets`, or `DROP COLUMN sheets`.
- `WHERE` chooses the rows. Without it, `UPDATE` and `DELETE` take every row. One
  `=` compares, and text stands in single quotes.
- `COUNT(*)` counts rows, and `SUM(cents)` adds up a column.
- `NULL` stands where a row has no value.

Rules in `CREATE TABLE` are called constraints, and the database refuses a row that
breaks one:

- `PRIMARY KEY` is the column that tells the rows apart. SQLite numbers an
  `INTEGER PRIMARY KEY` by itself.
- `NOT NULL` wants a value.
- `UNIQUE` allows each value once. `UNIQUE (day, room)` allows each pair once.
- `REFERENCES books (id)` wants a value that stands in that other table. SQLite
  checks this only on a connection that has run `PRAGMA foreign_keys = ON`.

## In Go

A `*sql.DB` is a pool: it keeps connections to the database and lends them out.

## Changing the tables later

A new version of a program often needs other tables than the last one. The steps
from one to the next are called migrations. 16_staged_migrations runs them, and
17_rename_without_a_break plans them for a program that must not stop.

16 is enough for one program with one database. Take a library if you also want steps
back, several kinds of databases, or a command that colleagues can run:

- [goose](https://github.com/pressly/goose) runs steps in SQL files or in Go.
- [golang-migrate](https://github.com/golang-migrate/migrate) has drivers for many
  databases, and two files for each step, one for the way back.

One `UPDATE` over a big table can hold up everybody who writes to it. People copy
such a table in parts, with a short transaction for each.

The [SQLite pages on its SQL](https://www.sqlite.org/lang.html) describe every
statement in full.
