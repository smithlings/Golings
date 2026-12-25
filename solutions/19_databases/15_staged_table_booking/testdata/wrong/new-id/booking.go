// Wrong: books the new place first and then deletes the old booking, in one transaction. The guest has an id in a message that nobody knows now.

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
	// ErrNoBooking means that there is no booking with this id.
	ErrNoBooking = errors.New("no such booking")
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
	r, err := checked(r)
	if err != nil {
		return 0, err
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

// Move gives the booking with this id the Table, Day, From and To of r. It keeps its id and
// its guest.
func (b *Book) Move(ctx context.Context, id int64, r Booking) error {
	r, err := checked(r)
	if err != nil {
		return err
	}
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	defer tx.Rollback()
	var guest string
	err = tx.QueryRowContext(ctx, "SELECT guest FROM bookings WHERE id = ?", id).Scan(&guest)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("move booking %d: %w", id, ErrNoBooking)
	}
	if err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	ok, err := free(ctx, tx, r, id)
	if err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	if !ok {
		return fmt.Errorf("move booking %d: %w", id, ErrTaken)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM bookings WHERE id = ?", id); err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO bookings (day, table_no, guest, starts, ends) VALUES (?, ?, ?, ?, ?)", r.Day, r.Table, guest, r.From, r.To)
	if err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	return tx.Commit()
}

// checked returns r with its times filled in, or an error if nobody can book it.
func checked(r Booking) (Booking, error) {
	if r.Table < 1 || r.Table > lastTable {
		return r, fmt.Errorf("table %d: %w", r.Table, ErrNoTable)
	}
	if r.From == "" && r.To == "" {
		r.From, r.To = opens, closes
	}
	if r.From == "" || r.To <= r.From {
		return r, fmt.Errorf("from %q to %q: %w", r.From, r.To, ErrTimes)
	}
	return r, nil
}

// free reports whether nobody but the booking with the id except has the table.
func free(ctx context.Context, q querier, r Booking, except int64) (bool, error) {
	var taken bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM bookings
		WHERE day = ? AND table_no = ? AND starts < ? AND ? < ends AND id <> ?)`,
		r.Day, r.Table, r.To, r.From, except).Scan(&taken)
	return !taken, err
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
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
