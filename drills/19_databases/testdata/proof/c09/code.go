package c09

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (s *Store) Sell(ctx context.Context, id, bags int) error {
	var left int
	row := s.db.QueryRowContext(ctx, "SELECT bags FROM seeds WHERE id = ?", id)
	if err := row.Scan(&left); err != nil {
		return fmt.Errorf("seed %d: %w", id, err)
	}
	if left < bags {
		return ErrTooFew
	}
	_, err := s.db.ExecContext(ctx, "UPDATE seeds SET bags = ? WHERE id = ?", left-bags, id)
	return err
}

var ErrTooFew = errors.New("too few bags")

type Store struct{ db *sql.DB }
