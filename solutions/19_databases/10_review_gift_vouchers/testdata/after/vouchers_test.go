package vouchers

import (
	"database/sql"
	"errors"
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

func TestRedeem(t *testing.T) {
	s := newStore(t)
	if err := s.Redeem(t.Context(), "book-1", 1250); err != nil {
		t.Fatal(err)
	}
	if err := s.Redeem(t.Context(), "book-1", 3800); !errors.Is(err, ErrTooLittle) {
		t.Errorf("got %v, want ErrTooLittle", err)
	}
	if got, err := s.Balance(t.Context(), "book-1"); got != 3750 || err != nil {
		t.Errorf("Balance = %d, %v, want 3750", got, err)
	}
}

func TestLastUses(t *testing.T) {
	s := newStore(t)
	for _, cents := range []int64{1000, 250} {
		if err := s.Redeem(t.Context(), "book-1", cents); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.LastUses(t.Context(), "book-1")
	if err != nil || len(got) != 2 || got[0].Cents != 250 || got[1].Cents != 1000 {
		t.Errorf("LastUses = %v, %v, want 250 and then 1000", got, err)
	}
}
