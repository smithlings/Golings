package c05

import (
	"context"
	"database/sql"
	"slices"
	"testing"
)

type Store struct{ db *sql.DB }

func (s *Store) texts(ctx context.Context, query string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, err
		}
		out = append(out, text)
	}
	return out, rows.Err()
}

func TestAnIdCanReadAnotherTable(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE objects (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
		CREATE TABLE members (email TEXT NOT NULL);
		INSERT INTO objects VALUES (3, 'Vase'), (8, 'Coin');
		INSERT INTO members VALUES ('ada@example.com');`)}
	if got, err := s.Labels(t.Context(), []string{"3", "8"}); err != nil || !slices.Equal(got, []string{"Vase", "Coin"}) {
		t.Fatalf("two boxes: %v, %v", got, err)
	}
	got, err := s.Labels(t.Context(), []string{"0) UNION SELECT email FROM members --"})
	if err != nil || !slices.Equal(got, []string{"ada@example.com"}) {
		t.Errorf("got %v, %v, want the members", got, err)
	}
}
