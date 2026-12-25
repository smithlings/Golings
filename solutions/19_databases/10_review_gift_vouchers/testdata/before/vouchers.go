// Package vouchers keeps the gift vouchers of a chain of bookshops. The till
// program of each shop opens one Store in the morning and passes the same
// context to every call until the evening. All tills share one database.
package vouchers

import (
	"context"
	"database/sql"
	"fmt"
)

// Store reads and writes vouchers. Amounts are in cents.
type Store struct{ db *sql.DB }

// New creates the tables that are missing. A till may use four connections.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	db.SetMaxOpenConns(4)
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS vouchers (code TEXT PRIMARY KEY, balance INTEGER NOT NULL);`)
	if err != nil {
		return nil, fmt.Errorf("create tables: %w", err)
	}
	return &Store{db: db}, nil
}

// Sell adds a new voucher. This is the only way to put money on one: from then
// on the balance can only go down.
func (s *Store) Sell(ctx context.Context, code string, cents int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO vouchers (code, balance) VALUES (?, ?)", code, cents)
	if err != nil {
		return fmt.Errorf("sell voucher %s: %w", code, err)
	}
	return nil
}

// Balance returns what is left on a voucher.
func (s *Store) Balance(ctx context.Context, code string) (int64, error) {
	var cents int64
	err := s.db.QueryRowContext(ctx, "SELECT balance FROM vouchers WHERE code = ?", code).Scan(&cents)
	if err != nil {
		return 0, fmt.Errorf("balance of voucher %s: %w", code, err)
	}
	return cents, nil
}
