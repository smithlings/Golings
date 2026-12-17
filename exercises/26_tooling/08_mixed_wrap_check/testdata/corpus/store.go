// Package corpus is a small order service: an in-memory store, a payment
// gateway client, the order logic and its HTTP handlers. It is sample code
// for the wrap checker.
package corpus

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// ErrNotFound is returned when no order has the requested id.
var ErrNotFound = errors.New("order not found")

// ErrConflict is returned when an order changed since it was read.
var ErrConflict = errors.New("order changed concurrently")

// Status is where an order is in its life.
type Status string

// The statuses an order moves through.
const (
	StatusOpen     Status = "open"
	StatusPaid     Status = "paid"
	StatusDeclined Status = "declined"
)

// Order is one customer order. Version goes up by one on every update.
type Order struct {
	ID       string    `json:"id"`
	Customer string    `json:"customer"`
	Cents    int64     `json:"cents"`
	Currency string    `json:"currency"`
	Status   Status    `json:"status"`
	Version  int       `json:"version"`
	Updated  time.Time `json:"updated"`
}

// Store keeps orders in memory. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	orders map[string]Order
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{orders: make(map[string]Order)}
}

// Get returns the order with the given id.
func (s *Store) Get(id string) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return Order{}, fmt.Errorf("get %s: %w", id, ErrNotFound)
	}
	return o, nil
}

// Put adds a new order at version 1.
func (s *Store) Put(o Order) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o.Version = 1
	s.orders[o.ID] = o
}

// Update stores o if nobody changed it since it was read, that is if the
// stored order still has o.Version.
func (s *Store) Update(o Order, now time.Time) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.orders[o.ID]
	if !ok {
		return Order{}, fmt.Errorf("update %s: %w", o.ID, ErrNotFound)
	}
	if cur.Version != o.Version {
		return Order{}, fmt.Errorf("update %s at version %d: %v", o.ID, o.Version, ErrConflict)
	}
	o.Version++
	o.Updated = now
	s.orders[o.ID] = o
	return o, nil
}

// LoadSnapshot fills the store from a JSON file written by SaveSnapshot.
// It runs once at startup; on error the process prints it and exits.
func (s *Store) LoadSnapshot(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read snapshot %s: %v", path, err)
	}
	var orders []Order
	if err := json.Unmarshal(raw, &orders); err != nil {
		return fmt.Errorf("parse snapshot %s: %w", path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range orders {
		s.orders[o.ID] = o
	}
	return nil
}
