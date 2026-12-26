package vouchers

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// newStore returns a store with one voucher of 50.00.
func newStore(t *testing.T) *Store {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "shop.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := New(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Sell(t.Context(), "book-1", 5000); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSell(t *testing.T) {
	if got, err := newStore(t).Balance(t.Context(), "book-1"); got != 5000 || err != nil {
		t.Errorf("Balance = %d, %v", got, err)
	}
}
