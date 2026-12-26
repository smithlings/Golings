package c07

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{ db *sql.DB }

func (s *Store) Expiring(ctx context.Context, month string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT email FROM members WHERE until = ?", month)
	if err != nil {
		return nil, fmt.Errorf("members until %s: %w", month, err)
	}
	defer rows.Close()
	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, fmt.Errorf("members until %s: %w", month, err)
		}
		emails = append(emails, email)
	}
	return emails, nil
}
