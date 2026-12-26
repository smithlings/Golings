package c10

import "testing"

func TestTheVisitStaysWithoutAnEntry(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE passes (card TEXT PRIMARY KEY, entries INTEGER NOT NULL CHECK (entries >= 0));
		CREATE TABLE visits (card TEXT NOT NULL);
		INSERT INTO passes VALUES ('p-1', 1);`)}
	if err := s.Enter(t.Context(), "p-1"); err != nil {
		t.Fatalf("first visit: %v", err)
	}
	if err := s.Enter(t.Context(), "p-1"); err == nil {
		t.Fatal("no error for an empty pass")
	}
	var visits int
	if err := s.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM visits").Scan(&visits); err != nil || visits != 2 {
		t.Errorf("%d visits, %v, want the refused one recorded too", visits, err)
	}
}
