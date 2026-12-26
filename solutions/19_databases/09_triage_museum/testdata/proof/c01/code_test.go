package c01

import "testing"

func TestADayWithoutSalesIsAnError(t *testing.T) {
	s := &Store{open(t, `
		CREATE TABLE sales (day TEXT NOT NULL, cents INTEGER NOT NULL);
		INSERT INTO sales VALUES ('2026-05-05', 1200), ('2026-05-05', 800);`)}
	if got, err := s.Takings(t.Context(), "2026-05-05"); got != 2000 || err != nil {
		t.Fatalf("Tuesday: %d, %v", got, err)
	}
	if got, err := s.Takings(t.Context(), "2026-05-04"); err == nil {
		t.Errorf("Monday: %d and no error", got)
	}
}
