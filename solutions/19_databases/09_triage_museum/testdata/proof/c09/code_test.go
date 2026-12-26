package c09

import "testing"

func TestNullAndEmptyPrintTheSame(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE objects (id INTEGER PRIMARY KEY, title TEXT NOT NULL, artist TEXT);
		INSERT INTO objects VALUES (1, 'Harbour', 'M. Quay'), (2, 'Vase', NULL), (3, 'Coin', '');`)}
	for id, want := range map[int64]string{1: "Harbour\nM. Quay", 2: "Vase", 3: "Coin"} {
		if got, err := s.LabelText(t.Context(), id); got != want || err != nil {
			t.Errorf("LabelText(%d) = %q, %v, want %q", id, got, err, want)
		}
	}
}
