package opendriver

import "testing"

func TestOpen(t *testing.T) {
	db, err := Open(t.Context())
	if err != nil {
		t.Fatalf("Open: %v (is the driver imported with _?)", err)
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
