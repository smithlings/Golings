package c05

import (
	"context"
	"database/sql"
	"fmt"
)

func (s *Store) Paid(ctx context.Context, customer string, euros int) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE customers SET points = points + ? WHERE id = ?", euros, customer)
	if err != nil {
		return fmt.Errorf("points for %s: %w", customer, err)
	}
	return nil
}

type Store struct {
	db *sql.DB
}
