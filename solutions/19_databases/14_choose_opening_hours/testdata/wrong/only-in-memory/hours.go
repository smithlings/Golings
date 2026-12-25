// Wrong: keeps everything in a map and never asks the database. After a restart the website is empty.

package openinghours

import (
	"context"
	"database/sql"
	"errors"
	"sync"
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
type Store struct {
	db  *sql.DB
	mu  sync.Mutex
	all map[string][]Span
}

func New(ctx context.Context, db *sql.DB) (*Store, error) {
	return &Store{db: db, all: map[string][]Span{}}, nil
}

func (s *Store) Save(ctx context.Context, p Pharmacy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.all[p.Name] = p.Hours
	return nil
}

func (s *Store) Get(ctx context.Context, name string) (Pharmacy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.all[name]
	if !ok {
		return Pharmacy{}, ErrNotFound
	}
	return Pharmacy{name, h}, nil
}
