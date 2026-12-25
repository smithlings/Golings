package proof

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	vouchers "github.com/smithlings/golings/solutions/19_databases/10_review_gift_vouchers/testdata/after"
	_ "modernc.org/sqlite"
)

func newStore(t *testing.T) (*vouchers.Store, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "shop.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := vouchers.New(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Sell(t.Context(), "book-1", 5000); err != nil {
		t.Fatal(err)
	}
	return s, db
}

// With one connection the two payments take turns. Both wait for it here, so
// the first one hands it to the second right after reading the balance.
func TestTwoTillsSpendTheSameMoney(t *testing.T) {
	s, db := newStore(t)
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	waiting := db.Stats().WaitCount
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if err := s.Redeem(t.Context(), "book-1", 4000); err != nil {
				t.Errorf("a payment was refused: %v", err)
			}
		})
	}
	for db.Stats().WaitCount < waiting+2 {
		time.Sleep(time.Millisecond)
	}
	conn.Close()
	wg.Wait()
	var paid int64
	if err := db.QueryRowContext(t.Context(), "SELECT SUM(cents) FROM uses").Scan(&paid); err != nil {
		t.Fatal(err)
	}
	left, err := s.Balance(t.Context(), "book-1")
	if paid != 8000 || left != 1000 || err != nil {
		t.Errorf("paid %d and %d left, %v, want 8000 paid from 5000", paid, left, err)
	}
}

func TestANegativeAmountAddsMoney(t *testing.T) {
	s, _ := newStore(t)
	if err := s.Redeem(t.Context(), "book-1", -2000); err != nil {
		t.Fatal(err)
	}
	if left, err := s.Balance(t.Context(), "book-1"); left != 7000 || err != nil {
		t.Errorf("%d left, %v, want 7000", left, err)
	}
}

func TestAFullReceiptKeepsItsConnection(t *testing.T) {
	s, db := newStore(t)
	for range 4 {
		if err := s.Redeem(t.Context(), "book-1", 100); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.LastUses(t.Context(), "book-1"); err != nil || db.Stats().InUse != 0 {
		t.Fatalf("four uses: %v, %d connections in use", err, db.Stats().InUse)
	}
	if err := s.Redeem(t.Context(), "book-1", 100); err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		if uses, err := s.LastUses(t.Context(), "book-1"); len(uses) != 5 || err != nil || db.Stats().InUse != i+1 {
			t.Fatalf("receipt %d: %v, %v, %d connections in use", i+1, uses, err, db.Stats().InUse)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.Balance(ctx, "book-1"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("after four receipts: %v, want the till to wait", err)
	}
}

// The deferred Rollback after a Commit changes nothing and leaves nothing open.
func TestRollbackAfterCommitIsHarmless(t *testing.T) {
	s, db := newStore(t)
	if err := s.Redeem(t.Context(), "book-1", 1250); err != nil {
		t.Fatal(err)
	}
	if left, err := s.Balance(t.Context(), "book-1"); left != 3750 || err != nil || db.Stats().InUse != 0 {
		t.Errorf("%d left, %v, %d connections in use", left, err, db.Stats().InUse)
	}
}

// Close does not forget an error that ended the loop. The view fails on its
// second row, because abs of the smallest integer overflows.
func TestErrAfterCloseStillReports(t *testing.T) {
	s, db := newStore(t)
	_, err := db.ExecContext(t.Context(), `
		DROP TABLE uses;
		CREATE TABLE raw (id INTEGER PRIMARY KEY, n INTEGER NOT NULL);
		INSERT INTO raw (n) VALUES (100), (-9223372036854775808), (300);
		CREATE VIEW uses AS SELECT id, 'book-1' AS code, '2026-05-04' AS day, abs(n) AS cents FROM raw;`)
	if err != nil {
		t.Fatal(err)
	}
	if uses, err := s.LastUses(t.Context(), "book-1"); len(uses) != 1 || err == nil {
		t.Errorf("got %v, %v, want one use and the error", uses, err)
	}
}

func TestTheDayIsInUTC(t *testing.T) {
	sydney, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		t.Skip(err)
	}
	s, db := newStore(t)
	if err := s.Redeem(t.Context(), "book-1", 1000); err != nil {
		t.Fatal(err)
	}
	var isUTC bool
	if err := db.QueryRowContext(t.Context(), "SELECT day = date('now') FROM uses").Scan(&isUTC); err != nil || !isUTC {
		t.Errorf("the day is not the date in UTC (%v)", err)
	}
	nine := time.Date(2026, 5, 4, 9, 0, 0, 0, sydney)
	if got := nine.UTC().Format(time.DateOnly); got != "2026-05-03" {
		t.Errorf("nine in the morning of 4 May in Sydney is %s in UTC", got)
	}
}

func TestTheTableTakesANegativeBalance(t *testing.T) {
	_, db := newStore(t)
	if _, err := db.ExecContext(t.Context(), "UPDATE vouchers SET balance = -1"); err != nil {
		t.Errorf("the table refused a balance below zero: %v", err)
	}
}
