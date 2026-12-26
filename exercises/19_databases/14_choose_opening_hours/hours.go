// I AM NOT DONE

// A health insurance company lists 400 pharmacies on its website. Each one has a page
// with its opening hours. When they change, the pharmacist fills in a form with
// the whole week and saves it.
//
// The database is new, and nobody has decided yet what it looks like. How do you store
// the hours?
//
// Done when: a Store from New keeps each Pharmacy, whatever its name is. A Store that is made
// from the same database later, after a restart, still has them all.
//   - Save stores a new one. If there is one with that name already, the new hours take
//     the place of all the old ones.
//   - Get returns it with the hours in the order in which they were saved. Many
//     pharmacies close for lunch, so a day can have more than one Span.
//   - if there is no such pharmacy, the error of Get wraps ErrNotFound. One that has no
//     hours, because it is being rebuilt, is found.
//   - whoever calls Get during a Save gets the old week or the new one, never a mix.
package openinghours

import (
	"context"
	"database/sql"
	"errors"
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
	return &Store{db: db}, nil
}

// Save stores p.
func (s *Store) Save(ctx context.Context, p Pharmacy) error {
	return errors.New("not written yet")
}

// Get returns the pharmacy with that name.
func (s *Store) Get(ctx context.Context, name string) (Pharmacy, error) {
	return Pharmacy{}, errors.New("not written yet")
}
