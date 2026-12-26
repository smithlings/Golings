// Sound: a booking has a row in a second table for every minute, and a UNIQUE rule on day, table and minute refuses the overlap. The database keeps the rule itself, even against code that forgets to ask. The price is 120 rows for two hours.

package tables

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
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
		);
		CREATE TABLE IF NOT EXISTS minutes (
			booking  INTEGER NOT NULL REFERENCES bookings (id),
			day      TEXT NOT NULL,
			table_no INTEGER NOT NULL,
			minute   INTEGER NOT NULL,
			UNIQUE (day, table_no, minute)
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
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("book table %d: %w", r.Table, err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "INSERT INTO bookings (day, table_no, guest, starts, ends) VALUES (?, ?, ?, ?, ?)", r.Day, r.Table, r.Guest, r.From, r.To)
	if err != nil {
		return 0, fmt.Errorf("book table %d: %w", r.Table, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("book table %d: %w", r.Table, err)
	}
	if err := occupy(ctx, tx, id, r); err != nil {
		return 0, fmt.Errorf("book table %d: %w", r.Table, err)
	}
	return id, tx.Commit()
}

// occupy writes a row for each minute in which the booking has the table.
func occupy(ctx context.Context, tx *sql.Tx, id int64, r Booking) error {
	var h1, m1, h2, m2 int
	if _, err := fmt.Sscanf(r.From+" "+r.To, "%d:%d %d:%d", &h1, &m1, &h2, &m2); err != nil {
		return ErrTimes
	}
	_, err := tx.ExecContext(ctx, `
		WITH RECURSIVE m (n) AS (SELECT ? UNION ALL SELECT n + 1 FROM m WHERE n + 1 < ?)
		INSERT INTO minutes SELECT ?, ?, ?, n FROM m`, h1*60+m1, h2*60+m2, id, r.Day, r.Table)
	if e, ok := errors.AsType[*sqlite.Error](err); ok && e.Code() == 2067 {
		return ErrTaken
	}
	return err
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
	res, err := tx.ExecContext(ctx, "UPDATE bookings SET day = ?, table_no = ?, starts = ?, ends = ? WHERE id = ?", r.Day, r.Table, r.From, r.To, id)
	if err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	} else if n == 0 {
		return fmt.Errorf("move booking %d: %w", id, ErrNoBooking)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM minutes WHERE booking = ?", id); err != nil {
		return fmt.Errorf("move booking %d: %w", id, err)
	}
	if err := occupy(ctx, tx, id, r); err != nil {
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
