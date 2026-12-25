package c04

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

type Store struct {
	db   *sql.DB
	verb string // how memberName adds the error: %w or %v
}

func (s *Store) memberName(ctx context.Context, card string) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, "SELECT name FROM members WHERE card = ?", card).Scan(&name)
	if err != nil {
		return "", fmt.Errorf("member with card %s: "+s.verb, card, err)
	}
	return name, nil
}

func TestTheVerbDecides(t *testing.T) {
	db := open(t, `
		CREATE TABLE members (card TEXT PRIMARY KEY, name TEXT NOT NULL);
		INSERT INTO members VALUES ('m-1', 'Ada');`)
	for _, verb := range []string{"%w", "%v"} {
		s := &Store{db, verb}
		if got, err := s.Greeting(t.Context(), "m-1"); got != "Welcome, Ada" || err != nil {
			t.Errorf("%s, known card: %q, %v", verb, got, err)
		}
	}
	if got, err := (&Store{db, "%w"}).Greeting(t.Context(), "m-2"); !strings.Contains(got, "desk") || err != nil {
		t.Errorf("%%w, unknown card: %q, %v, want the text", got, err)
	}
	if got, err := (&Store{db, "%v"}).Greeting(t.Context(), "m-2"); got != "" || err == nil {
		t.Errorf("%%v, unknown card: %q, %v, want an error", got, err)
	}
}
