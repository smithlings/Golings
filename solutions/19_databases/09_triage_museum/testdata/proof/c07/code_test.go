package c07

import "testing"

// members is a view here, and the database fails on its third row: abs of the
// smallest integer overflows. It stands in for a lost connection.
func TestHalfAListLooksComplete(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE cards (id INTEGER PRIMARY KEY, n INTEGER NOT NULL);
		INSERT INTO cards (n) VALUES (1), (2), (-9223372036854775808), (4);
		CREATE VIEW members AS
			SELECT 'member' || abs(n) || '@example.com' AS email, '2026-05' AS until FROM cards;`)}
	got, err := s.Expiring(t.Context(), "2026-05")
	if len(got) != 2 || err != nil {
		t.Errorf("got %v, %v, want two of four members and no error", got, err)
	}
	rows, err := s.db.QueryContext(t.Context(), "SELECT email FROM members")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if rows.Err() == nil {
		t.Error("rows.Err knows nothing about the failure")
	}
}
