package c05

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestTheSecondCallAddsPoints(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TABLE customers (id TEXT PRIMARY KEY, points INTEGER NOT NULL); INSERT INTO customers VALUES ('ana', 10)"); err != nil {
		t.Fatal(err)
	}
	s := &Store{db: db}
	for calls := 1; calls <= 2; calls++ {
		if err := s.Paid(t.Context(), "ana", 40); err != nil {
			t.Fatal(err)
		}
		var got int
		if err := db.QueryRow("SELECT points FROM customers").Scan(&got); err != nil {
			t.Fatal(err)
		}
		if want := 10 + 40*calls; got != want {
			t.Errorf("after %d calls: %d, want %d", calls, got, want)
		}
	}
}
