package c03

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{ db *sql.DB }

func (s *Store) Donation(ctx context.Context, paymentID string, cents int64) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO donations (payment_id, cents) VALUES (?, ?) ON CONFLICT DO NOTHING",
		paymentID, cents)
	if err != nil {
		return fmt.Errorf("donation %s: %w", paymentID, err)
	}
	return nil
}
