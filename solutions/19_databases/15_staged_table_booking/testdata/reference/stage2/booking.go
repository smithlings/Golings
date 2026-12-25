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
	// ErrTimes means that a booking does not end after it begins.
	ErrTimes = errors.New("not a time from and a later time to")
)

const lastTable = 8 // they have the numbers 1 to 8

// Booking is one table for one guest. From and To are times such as 19:30. Without both
// it is for the whole evening.
type Booking struct {
	ID    int64
	Table int
	Day   string // such as 2026-03-09
	Guest string
	From  string
	To    string // the table is free again
}

// The whole evening.
const opens, closes = "17:00", "24:00"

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
			starts   TEXT NOT NULL,
			ends     TEXT NOT NULL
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
	if r.From == "" && r.To == "" {
		r.From, r.To = opens, closes
	}
	if r.From == "" || r.To <= r.From {
		return 0, fmt.Errorf("from %q to %q: %w", r.From, r.To, ErrTimes)
	}
	// Two bookings overlap if each begins before the other one ends.
	res, err := b.db.ExecContext(ctx, `
		INSERT INTO bookings (day, table_no, guest, starts, ends)
		SELECT @day, @table, @guest, @from, @to
		WHERE NOT EXISTS (
			SELECT 1 FROM bookings
			WHERE day = @day AND table_no = @table AND starts < @to AND @from < ends
		)`,
		sql.Named("day", r.Day), sql.Named("table", r.Table), sql.Named("guest", r.Guest),
		sql.Named("from", r.From), sql.Named("to", r.To))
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

// Evening returns the bookings of one day, by table and time.
func (b *Book) Evening(ctx context.Context, day string) ([]Booking, error) {
	rows, err := b.db.QueryContext(ctx,
		"SELECT id, table_no, day, guest, starts, ends FROM bookings WHERE day = ? ORDER BY table_no, starts", day)
	if err != nil {
		return nil, fmt.Errorf("evening of %s: %w", day, err)
	}
	defer rows.Close()
	var all []Booking
	for rows.Next() {
		var r Booking
		if err := rows.Scan(&r.ID, &r.Table, &r.Day, &r.Guest, &r.From, &r.To); err != nil {
			return nil, fmt.Errorf("evening of %s: %w", day, err)
		}
		all = append(all, r)
	}
	return all, rows.Err()
}
