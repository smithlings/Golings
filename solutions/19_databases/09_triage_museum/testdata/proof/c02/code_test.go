package c02

import (
	"context"
	"database/sql"
	"testing"
)

type Member struct{ Name, City string }

type Store struct{ db *sql.DB }

func (s *Store) members(ctx context.Context, query string) ([]Member, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.Name, &m.City); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func TestOnlyKnownOrdersReachTheQuery(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE members (name TEXT, city TEXT, joined TEXT);
		INSERT INTO members VALUES ('Ben', 'York', '2025-01-01'), ('Ada', 'Leeds', '2024-01-01'), ('Cat', 'Bath', '2026-01-01');`)}
	for sort, first := range map[string]string{
		"name": "Ada", "newest": "Cat", "city": "Cat", "": "Ada", "NAME": "Ada",
		"name; DROP TABLE members": "Ada", "(SELECT 1/0)": "Ada",
	} {
		got, err := s.Sorted(t.Context(), sort)
		if err != nil || len(got) != 3 || got[0].Name != first {
			t.Errorf("Sorted(%q) = %v, %v, want %s first", sort, got, err, first)
		}
	}
}
