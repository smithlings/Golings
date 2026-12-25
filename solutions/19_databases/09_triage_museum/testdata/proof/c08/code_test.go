package c08

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTheSizeOfThePoolDecides(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE tours (id INTEGER PRIMARY KEY, day TEXT, title TEXT);
		CREATE TABLE guides (tour_id INTEGER, name TEXT);
		INSERT INTO tours VALUES (1, 'mon', 'Coins'), (2, 'mon', 'Maps');
		INSERT INTO guides VALUES (1, 'Ada'), (2, 'Ben');`)}
	got, err := s.Today(t.Context(), "mon")
	if err != nil || len(got) != 2 || got[1].Guide != "Ben" {
		t.Fatalf("without a limit: %v, %v", got, err)
	}
	s.db.SetMaxOpenConns(1)
	// Without the deadline this call would never return.
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if got, err := s.Today(ctx, "mon"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("with one connection: %v, %v, want it to wait until the deadline", got, err)
	}
}
