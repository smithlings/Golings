package c06

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{ db *sql.DB }

func (s *Store) Reserve(ctx context.Context, tour int64, people int) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE tours SET places = places - ? WHERE id = ? AND places >= ?",
		people, tour, people)
	if err != nil {
		return false, fmt.Errorf("reserve tour %d: %w", tour, err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
