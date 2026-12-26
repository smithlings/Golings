package c08

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{ db *sql.DB }

type Tour struct {
	ID           int64
	Title, Guide string
}

func (s *Store) Today(ctx context.Context, day string) ([]Tour, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, title FROM tours WHERE day = ?", day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tours []Tour
	for rows.Next() {
		var t Tour
		if err := rows.Scan(&t.ID, &t.Title); err != nil {
			return nil, err
		}
		guide := s.db.QueryRowContext(ctx, "SELECT name FROM guides WHERE tour_id = ?", t.ID)
		if err := guide.Scan(&t.Guide); err != nil {
			return nil, fmt.Errorf("guide of tour %d: %w", t.ID, err)
		}
		tours = append(tours, t)
	}
	return tours, rows.Err()
}
