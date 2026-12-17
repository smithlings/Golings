// Package store keeps customers and invoices. It stands in for a Postgres
// store; this copy keeps everything in memory.
package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// ErrNotFound is returned when no row has the given ID.
var ErrNotFound = errors.New("store: not found")

// Customer is a row in the customers table.
type Customer struct {
	ID    string
	Email string
}

// Invoice is a row in the invoices table.
type Invoice struct {
	ID         string
	CustomerID string
	Cents      int
	Paid       bool
}

// Store is the database.
type Store struct {
	mu        sync.Mutex
	customers map[string]Customer
	invoices  map[string]Invoice
}

// NewStore opens the store.
func NewStore() *Store {
	return &Store{customers: map[string]Customer{}, invoices: map[string]Invoice{}}
}

// GetCustomer returns one customer.
func (s *Store) GetCustomer(ctx context.Context, id string) (Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.customers[id]
	if !ok {
		return Customer{}, fmt.Errorf("customer %q: %w", id, ErrNotFound)
	}
	return c, nil
}

// SaveCustomer inserts or replaces a customer.
func (s *Store) SaveCustomer(ctx context.Context, c Customer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.customers[c.ID] = c
	return nil
}

// ListInvoices returns a customer's invoices, ordered by ID.
func (s *Store) ListInvoices(ctx context.Context, customerID string) ([]Invoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Invoice
	for _, inv := range s.invoices {
		if inv.CustomerID == customerID {
			out = append(out, inv)
		}
	}
	slices.SortFunc(out, func(a, b Invoice) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// GetInvoice returns one invoice.
func (s *Store) GetInvoice(ctx context.Context, id string) (Invoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.invoices[id]
	if !ok {
		return Invoice{}, fmt.Errorf("invoice %q: %w", id, ErrNotFound)
	}
	return inv, nil
}

// SaveInvoice inserts or replaces an invoice.
func (s *Store) SaveInvoice(ctx context.Context, inv Invoice) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invoices[inv.ID] = inv
	return nil
}

// DeleteInvoice removes an invoice.
func (s *Store) DeleteInvoice(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.invoices[id]; !ok {
		return fmt.Errorf("invoice %q: %w", id, ErrNotFound)
	}
	delete(s.invoices, id)
	return nil
}

// MarkPaid marks an invoice paid.
func (s *Store) MarkPaid(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.invoices[id]
	if !ok {
		return fmt.Errorf("invoice %q: %w", id, ErrNotFound)
	}
	inv.Paid = true
	s.invoices[id] = inv
	return nil
}

// Close releases the connection.
func (s *Store) Close() error { return nil }
