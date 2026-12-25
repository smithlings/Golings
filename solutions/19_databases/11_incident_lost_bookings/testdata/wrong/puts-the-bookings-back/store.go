// Wrong: reads the bookings, replaces the member and writes them back. They get new IDs, and the one in the mail to the member is gone.

package lostbookings

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

// The tables, as they are in the database of the hall and in the tests:
//
//	CREATE TABLE members (
//		id     INTEGER PRIMARY KEY,
//		name   TEXT NOT NULL,
//		street TEXT NOT NULL,
//		locker INTEGER               -- entered at the reception
//	);
//	CREATE TABLE bookings (
//		id        INTEGER PRIMARY KEY,
//		member_id INTEGER NOT NULL REFERENCES members (id) ON DELETE CASCADE,
//		court     INTEGER NOT NULL,
//		day       TEXT NOT NULL,
//		UNIQUE (court, day)
//	);

// Store is the database of the hall.
type Store struct {
	db *sql.DB
}

// Open opens the database file. SQLite checks REFERENCES only when a connection
// asks for it, so each one does. Every _pragma in the path sets an option of SQLite,
// and busy_timeout is how many milliseconds a statement waits for another writer.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Booking is one court for one evening.
type Booking struct {
	Court int
	Day   string // such as 2026-03-09
}

// AddBooking books a court for a member.
func (s *Store) AddBooking(ctx context.Context, member int64, b Booking) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO bookings (member_id, court, day) VALUES (?, ?, ?)", member, b.Court, b.Day)
	return err
}

// Bookings returns the bookings of a member, the next one first.
func (s *Store) Bookings(ctx context.Context, member int64) ([]Booking, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT court, day FROM bookings WHERE member_id = ? ORDER BY day, court", member)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bookings []Booking
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.Court, &b.Day); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}

// inTx runs f in a transaction, so that all of it happens or nothing.
func (s *Store) inTx(ctx context.Context, f func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// allMembers returns the members by their ID.
func allMembers(ctx context.Context, tx *sql.Tx) (map[int64]Member, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, name, street FROM members")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := make(map[int64]Member)
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Name, &m.Street); err != nil {
			return nil, err
		}
		members[m.ID] = m
	}
	return members, rows.Err()
}

func saveMember(ctx context.Context, tx *sql.Tx, m Member) error {
	type row struct {
		id, court int64
		day       string
	}
	var kept []row
	rows, err := tx.QueryContext(ctx, "SELECT id, court, day FROM bookings WHERE member_id = ?", m.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.court, &r.day); err != nil {
			return err
		}
		kept = append(kept, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO members (id, name, street, locker) VALUES (?, ?, ?, (SELECT locker FROM members WHERE id = ?))`, m.ID, m.Name, m.Street, m.ID)
	if err != nil {
		return err
	}
	for _, r := range kept {
		if _, err := tx.ExecContext(ctx, "INSERT INTO bookings (member_id, court, day) VALUES (?, ?, ?)", m.ID, r.court, r.day); err != nil {
			return err
		}
	}
	return nil
}

// deleteMember deletes a member who has left, and with the row the bookings.
func deleteMember(ctx context.Context, tx *sql.Tx, id int64) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM members WHERE id = ?", id)
	return err
}
