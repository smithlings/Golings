package opendriver

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestOpen(t *testing.T) {
	db, err := Open(t.Context(), ":memory:")
	if err != nil {
		t.Fatalf("Open: %v, want a database that answers", err)
	}
	defer db.Close()

	var answer int
	if err := db.QueryRowContext(t.Context(), "SELECT 6 * 7").Scan(&answer); err != nil {
		t.Fatalf("query on the opened database: %v", err)
	}
	if answer != 42 {
		t.Errorf("SELECT 6 * 7 = %d, want 42", answer)
	}
}

// openers counts the goroutines a *sql.DB runs until it is closed.
func openers() int {
	buf := make([]byte, 1<<20)
	return strings.Count(string(buf[:runtime.Stack(buf, true)]), "database/sql.(*DB).connectionOpener")
}

func TestOpenUnreachable(t *testing.T) {
	before := openers()
	db, err := Open(t.Context(), "file:/nonexistent-golings/orders.db?mode=ro")
	if err == nil {
		db.Close()
		t.Fatal("Open on a missing read-only file returned no error, want the error from reaching the database")
	}
	if db != nil {
		t.Errorf("Open returned a database along with the error %v, want nil", err)
	}
	// A *sql.DB keeps a goroutine until Close; it stops shortly after.
	for range 50 {
		if openers() <= before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("after the failed Open, %d database goroutines are still running, want %d", openers(), before)
}
