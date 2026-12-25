package openinghours

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound means that there is no pharmacy with that name.
var ErrNotFound = errors.New("no such pharmacy")

// Span is a time in which a pharmacy is open.
type Span struct {
	Day    time.Weekday
	Opens  string // such as 08:30
	Closes string // up to 24 hours later, so Friday 22:00 to 06:00 ends on Saturday
}

// Pharmacy is one page of the website.
type Pharmacy struct {
	Name  string
	Hours []Span
}

// Store keeps the pharmacies in a database, with one row for each Span.
type Store struct{ db *sql.DB }

// New creates the tables in db, if they are not there yet, and returns a Store that uses them.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS pharmacies (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
		CREATE TABLE IF NOT EXISTS spans (
			id       INTEGER PRIMARY KEY, -- in the order of the week that was saved
			pharmacy INTEGER NOT NULL REFERENCES pharmacies (id),
			day      INTEGER NOT NULL, -- 0 is Sunday
			opens    TEXT NOT NULL,
			closes   TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS spans_by_pharmacy ON spans (pharmacy);
		CREATE INDEX IF NOT EXISTS spans_by_day ON spans (day)`)
	if err != nil {
		return nil, fmt.Errorf("create the tables: %w", err)
	}
	return &Store{db: db}, nil
}

// Save stores p.
func (s *Store) Save(ctx context.Context, p Pharmacy) error {
	if err := s.save(ctx, p); err != nil {
		return fmt.Errorf("save %s: %w", p.Name, err)
	}
	return nil
}

func (s *Store) save(ctx context.Context, p Pharmacy) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO pharmacies (name) VALUES (?)
		ON CONFLICT (name) DO UPDATE SET name = excluded.name
		RETURNING id`, p.Name).Scan(&id)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM spans WHERE pharmacy = ?", id); err != nil {
		return err
	}
	for _, h := range p.Hours {
		_, err := tx.ExecContext(ctx, "INSERT INTO spans (pharmacy, day, opens, closes) VALUES (?, ?, ?, ?)",
			id, h.Day, h.Opens, h.Closes)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Get returns the pharmacy with that name.
func (s *Store) Get(ctx context.Context, name string) (Pharmacy, error) {
	p := Pharmacy{Name: name}
	var id int64
	err := s.db.QueryRowContext(ctx, "SELECT id FROM pharmacies WHERE name = ?", name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	if err != nil {
		return Pharmacy{}, fmt.Errorf("get %s: %w", name, err)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT day, opens, closes FROM spans WHERE pharmacy = ? ORDER BY id", id)
	if err != nil {
		return Pharmacy{}, fmt.Errorf("get %s: %w", name, err)
	}
	defer rows.Close()
	for rows.Next() {
		var h Span
		if err := rows.Scan(&h.Day, &h.Opens, &h.Closes); err != nil {
			return Pharmacy{}, fmt.Errorf("get %s: %w", name, err)
		}
		p.Hours = append(p.Hours, h)
	}
	if err := rows.Err(); err != nil {
		return Pharmacy{}, fmt.Errorf("get %s: %w", name, err)
	}
	return p, nil
}

// OpenAt returns the names of all pharmacies that are open on that day at that time,
// such as 23:15, in the order of the alphabet.
func (s *Store) OpenAt(ctx context.Context, day time.Weekday, clock string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT name FROM spans JOIN pharmacies ON pharmacies.id = pharmacy
		WHERE day = @today AND opens <= @clock AND (closes <= opens OR @clock < closes)
		   OR day = @yesterday AND closes <= opens AND @clock < closes
		ORDER BY name`,
		sql.Named("today", day), sql.Named("yesterday", (day+6)%7), sql.Named("clock", clock))
	if err != nil {
		return nil, fmt.Errorf("open pharmacies: %w", err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("open pharmacies: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("open pharmacies: %w", err)
	}
	return names, nil
}
