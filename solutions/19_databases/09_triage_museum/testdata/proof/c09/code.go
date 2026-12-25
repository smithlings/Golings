package c09

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type Store struct{ db *sql.DB }

func (s *Store) LabelText(ctx context.Context, id int64) (string, error) {
	var title string
	var artist sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT title, artist FROM objects WHERE id = ?", id).Scan(&title, &artist)
	if err != nil {
		return "", fmt.Errorf("label of object %d: %w", id, err)
	}
	return strings.TrimSpace(title + "\n" + artist.String), nil
}
