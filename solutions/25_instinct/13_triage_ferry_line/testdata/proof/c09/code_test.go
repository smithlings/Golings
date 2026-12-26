package c09

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestTheSecondCallChangesNothing(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TABLE tickets (code TEXT PRIMARY KEY, paid BOOLEAN NOT NULL); INSERT INTO tickets VALUES ('F17', FALSE)"); err != nil {
		t.Fatal(err)
	}
	s := &Store{db: db}
	for calls := 1; calls <= 2; calls++ {
		if err := s.TicketPaid(t.Context(), "F17"); err != nil {
			t.Fatal(err)
		}
		var got int
		if err := db.QueryRow("SELECT CAST(paid AS INTEGER) FROM tickets").Scan(&got); err != nil {
			t.Fatal(err)
		}
		if want := 1; got != want {
			t.Errorf("after %d calls: %d, want %d", calls, got, want)
		}
	}
}
