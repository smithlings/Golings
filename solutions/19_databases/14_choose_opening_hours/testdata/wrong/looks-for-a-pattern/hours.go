// Wrong: asks with LIKE. A % in a name then stands for anything, and Get returns the week of another pharmacy.

package openinghours

import (
	"context"
	"database/sql"
	"encoding/json"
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

// Store keeps the pharmacies in a database.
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
	err := s.db.QueryRowContext(ctx, "SELECT hours FROM pharmacies WHERE name LIKE ?", name).Scan(&hours)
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
