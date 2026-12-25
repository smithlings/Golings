package c01

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{ db *sql.DB }

func (s *Store) Takings(ctx context.Context, day string) (int64, error) {
	var cents int64
	err := s.db.QueryRowContext(ctx, "SELECT SUM(cents) FROM sales WHERE day = ?", day).Scan(&cents)
	if err != nil {
		return 0, fmt.Errorf("takings on %s: %w", day, err)
	}
	return cents, nil
}
