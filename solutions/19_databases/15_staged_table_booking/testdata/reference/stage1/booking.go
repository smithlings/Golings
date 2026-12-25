// A small restaurant has eight tables. Until now the bookings were in a paper book next
// to the phone. Now two computers have them, one at the door and one in the kitchen, and
// both use the same database. You write the part that books.
//
// This exercise comes in three stages. Each stage adds tests, and the runner shows
// the next one only once the current one passes. After each stage it prints how many
// lines you changed, next to what the reference changed. Write stage 1 the way you
// would at work, without guessing what comes next. No real evening is in the database
// yet, so you can change the table in New whenever you like.
//
// db is a SQLite database, opened so that a transaction locks it for writing as soon as it
// begins. A second writer waits for up to five seconds. An INSERT with ON CONFLICT DO
// NOTHING adds no row when a UNIQUE rule is against it.
//
// Done when: Reserve, on a Book from New, takes a Booking for one evening and returns its id.
//
//   - Evening shows it then, on both computers. It is finished.
//   - if somebody has the table on that Day, the error wraps ErrTaken and nothing changes. This
//     is so too when both computers book at the same moment: one of them gets the table.
//   - if there is no such table, the error wraps ErrNoTable. Any other error of the
//     database is returned, and is not ErrTaken.
//   - Stages 2 and 3 follow. The runner shows them when you get there.
package tables

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	// ErrTaken means that somebody else has the table.
	ErrTaken = errors.New("this table is taken")
	// ErrNoTable means that the restaurant has no table with this number.
	ErrNoTable = errors.New("no such table")
)

const lastTable = 8 // they have the numbers 1 to 8

// Booking is one table for one guest.
type Booking struct {
	ID    int64
	Table int
	Day   string // such as 2026-03-09
	Guest string
}

// Book has the bookings of the restaurant.
type Book struct{ db *sql.DB }

// New creates the table in db, if it is not there yet, and returns a Book that uses it.
func New(ctx context.Context, db *sql.DB) (*Book, error) {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS bookings (
			id       INTEGER PRIMARY KEY,
			day      TEXT NOT NULL,
			table_no INTEGER NOT NULL,
			guest    TEXT NOT NULL,
			UNIQUE (day, table_no)
		)`)
	if err != nil {
		return nil, fmt.Errorf("create the table: %w", err)
	}
	return &Book{db: db}, nil
}

// Reserve books a table and returns the id of the booking. The ID in r does not count.
func (b *Book) Reserve(ctx context.Context, r Booking) (int64, error) {
	if r.Table < 1 || r.Table > lastTable {
		return 0, fmt.Errorf("table %d: %w", r.Table, ErrNoTable)
	}
	res, err := b.db.ExecContext(ctx, `
		INSERT INTO bookings (day, table_no, guest) VALUES (?, ?, ?)
		ON CONFLICT DO NOTHING`,
		r.Day, r.Table, r.Guest)
	if err != nil {
		return 0, fmt.Errorf("book table %d: %w", r.Table, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("book table %d: %w", r.Table, err)
	}
	if n == 0 {
		return 0, fmt.Errorf("table %d on %s: %w", r.Table, r.Day, ErrTaken)
	}
	return res.LastInsertId()
}

// Evening returns the bookings of one day, by table.
func (b *Book) Evening(ctx context.Context, day string) ([]Booking, error) {
	rows, err := b.db.QueryContext(ctx,
		"SELECT id, table_no, day, guest FROM bookings WHERE day = ? ORDER BY table_no", day)
	if err != nil {
		return nil, fmt.Errorf("evening of %s: %w", day, err)
	}
	defer rows.Close()
	var all []Booking
	for rows.Next() {
		var r Booking
		if err := rows.Scan(&r.ID, &r.Table, &r.Day, &r.Guest); err != nil {
			return nil, fmt.Errorf("evening of %s: %w", day, err)
		}
		all = append(all, r)
	}
	return all, rows.Err()
}
