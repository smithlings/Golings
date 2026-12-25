package c06

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestATourIsNeverOverbooked(t *testing.T) {
	// busy_timeout makes a second writer wait for the first one.
	s := &Store{open(t, `
		CREATE TABLE tours (id INTEGER PRIMARY KEY, places INTEGER NOT NULL);
		INSERT INTO tours VALUES (1, 20);`)}
	s.db.SetMaxOpenConns(4)
	var yes, no atomic.Int64
	var wg sync.WaitGroup
	for range 15 {
		wg.Go(func() {
			ok, err := s.Reserve(t.Context(), 1, 3)
			switch {
			case err != nil:
				t.Error(err)
			case ok:
				yes.Add(1)
			default:
				no.Add(1)
			}
		})
	}
	wg.Wait()
	var left int
	if err := s.db.QueryRowContext(t.Context(), "SELECT places FROM tours").Scan(&left); err != nil {
		t.Fatal(err)
	}
	if yes.Load() != 6 || no.Load() != 9 || left != 2 {
		t.Errorf("%d yes, %d no, %d places left, want 6, 9 and 2", yes.Load(), no.Load(), left)
	}
}
