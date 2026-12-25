package c09

import (
	"context"
	"database/sql"
	"fmt"
)

func (s *Store) TicketPaid(ctx context.Context, code string) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE tickets SET paid = TRUE WHERE code = ?", code)
	if err != nil {
		return fmt.Errorf("ticket %s: %w", code, err)
	}
	return nil
}

type Store struct {
	db *sql.DB
}
