package c03

import "testing"

func TestTheTableDecides(t *testing.T) {
	for column, want := range map[string]int64{
		"payment_id TEXT NOT NULL UNIQUE": 2000,
		"payment_id TEXT NOT NULL":        4000,
	} {
		s := &Store{open(t, "CREATE TABLE donations (id INTEGER PRIMARY KEY, "+column+", cents INTEGER NOT NULL)")}
		for range 2 {
			if err := s.Donation(t.Context(), "pay_81", 2000); err != nil {
				t.Fatal(err)
			}
		}
		// Naming the column turns a missing constraint into an error.
		_, err := s.db.ExecContext(t.Context(), "INSERT INTO donations (payment_id, cents) VALUES ('pay_81', 2000) ON CONFLICT (payment_id) DO NOTHING")
		if (err == nil) != (want == 2000) {
			t.Errorf("%s: with the column named: %v", column, err)
		}
		var sum int64
		if err := s.db.QueryRowContext(t.Context(), "SELECT SUM(cents) FROM donations").Scan(&sum); err != nil || sum != want {
			t.Errorf("%s: the board shows %d, %v, want %d", column, sum, err, want)
		}
	}
}
