// Package vouchers keeps the gift vouchers of a chain of bookshops. The till
// program of each shop opens one Store in the morning and passes the same
// context to every call until the evening. All tills share one database.
package vouchers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrTooLittle means that a voucher does not hold the amount.
var ErrTooLittle = errors.New("not enough left on the voucher")

const receiptLines = 5

// Use is one payment with a voucher.
type Use struct {
	Day   string
	Cents int64
}

// Store reads and writes vouchers. Amounts are in cents.
type Store struct{ db *sql.DB }

// New creates the tables that are missing. A till may use four connections.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	db.SetMaxOpenConns(4)
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS vouchers (code TEXT PRIMARY KEY, balance INTEGER NOT NULL);
		CREATE TABLE IF NOT EXISTS uses (id INTEGER PRIMARY KEY, code TEXT NOT NULL,
			day TEXT NOT NULL DEFAULT CURRENT_DATE, cents INTEGER NOT NULL);`)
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

// Redeem pays with a voucher. cents is the amount as typed at the till.
func (s *Store) Redeem(ctx context.Context, code string, cents int64) error {
	balance, err := s.Balance(ctx, code)
	if err != nil {
		return err
	}
	if cents > balance {
		return ErrTooLittle
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("redeem voucher %s: %w", code, err)
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "UPDATE vouchers SET balance = ? WHERE code = ?", balance-cents, code)
	if err != nil {
		return fmt.Errorf("redeem voucher %s: %w", code, err)
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO uses (code, cents) VALUES (?, ?)", code, cents)
	if err != nil {
		return fmt.Errorf("record use of voucher %s: %w", code, err)
	}
	return tx.Commit()
}

// LastUses returns the latest payments, newest first, as many as fit a receipt.
func (s *Store) LastUses(ctx context.Context, code string) ([]Use, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT day, cents FROM uses WHERE code = ? ORDER BY id DESC", code)
	if err != nil {
		return nil, fmt.Errorf("uses of voucher %s: %w", code, err)
	}
	var uses []Use
	for rows.Next() {
		var u Use
		if err := rows.Scan(&u.Day, &u.Cents); err != nil {
			return nil, fmt.Errorf("uses of voucher %s: %w", code, err)
		}
		uses = append(uses, u)
		if len(uses) == receiptLines {
			return uses, nil
		}
	}
	rows.Close()
	return uses, rows.Err()
}
