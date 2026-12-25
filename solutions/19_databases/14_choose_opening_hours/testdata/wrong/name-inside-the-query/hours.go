// Wrong: writes the name into the text of the query. The quote in St John's ends the text there, and a name can do worse than that.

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

func New(ctx context.Context, db *sql.DB) (*Store, error) {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS pharmacies (name TEXT PRIMARY KEY, hours TEXT NOT NULL)`)
	return &Store{db: db}, err
}

func (s *Store) Save(ctx context.Context, p Pharmacy) error {
	hours, err := json.Marshal(p.Hours)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, fmt.Sprintf("INSERT OR REPLACE INTO pharmacies VALUES ('%s', '%s')", p.Name, hours))
	return err
}

func (s *Store) Get(ctx context.Context, name string) (Pharmacy, error) {
	var hours string
	err := s.db.QueryRowContext(ctx, fmt.Sprintf("SELECT hours FROM pharmacies WHERE name = '%s'", name)).Scan(&hours)
	if errors.Is(err, sql.ErrNoRows) {
		return Pharmacy{}, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	if err != nil {
		return Pharmacy{}, err
	}
	p := Pharmacy{Name: name}
	return p, json.Unmarshal([]byte(hours), &p.Hours)
}
