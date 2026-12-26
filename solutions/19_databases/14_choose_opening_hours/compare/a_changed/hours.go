package openinghours

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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

// Store keeps the pharmacies in a database, one row for each. The week is JSON in one column.
type Store struct{ db *sql.DB }

// New creates the tables in db, if they are not there yet, and returns a Store that uses them.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS pharmacies (name TEXT PRIMARY KEY, hours TEXT NOT NULL)")
	if err != nil {
		return nil, fmt.Errorf("create the tables: %w", err)
	}
	return &Store{db: db}, nil
}

// Save stores p.
func (s *Store) Save(ctx context.Context, p Pharmacy) error {
	hours, err := json.Marshal(p.Hours)
	if err != nil {
		return fmt.Errorf("save %s: %w", p.Name, err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO pharmacies (name, hours) VALUES (?, ?)
		ON CONFLICT (name) DO UPDATE SET hours = excluded.hours`, p.Name, string(hours))
	if err != nil {
		return fmt.Errorf("save %s: %w", p.Name, err)
	}
	return nil
}

// Get returns the pharmacy with that name.
func (s *Store) Get(ctx context.Context, name string) (Pharmacy, error) {
	var hours string
	err := s.db.QueryRowContext(ctx, "SELECT hours FROM pharmacies WHERE name = ?", name).Scan(&hours)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	if err != nil {
		return Pharmacy{}, fmt.Errorf("get %s: %w", name, err)
	}
	p := Pharmacy{Name: name}
	if err := json.Unmarshal([]byte(hours), &p.Hours); err != nil {
		return Pharmacy{}, fmt.Errorf("get %s: %w", name, err)
	}
	return p, nil
}

// OpenAt returns the names of all pharmacies that are open on that day at that time,
// such as 23:15, in the order of the alphabet.
func (s *Store) OpenAt(ctx context.Context, day time.Weekday, clock string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name, hours FROM pharmacies ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("open pharmacies: %w", err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name, hours string
		if err := rows.Scan(&name, &hours); err != nil {
			return nil, fmt.Errorf("open pharmacies: %w", err)
		}
		var week []Span
		if err := json.Unmarshal([]byte(hours), &week); err != nil {
			return nil, fmt.Errorf("open pharmacies: %s: %w", name, err)
		}
		if slices.ContainsFunc(week, func(h Span) bool { return h.contains(day, clock) }) {
			names = append(names, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("open pharmacies: %w", err)
	}
	return names, nil
}

func (h Span) contains(day time.Weekday, clock string) bool {
	overnight := h.Closes <= h.Opens
	if h.Day == day && h.Opens <= clock && (overnight || clock < h.Closes) {
		return true
	}
	return overnight && (h.Day+1)%7 == day && clock < h.Closes
}
