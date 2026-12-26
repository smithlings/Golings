package c08

import "testing"

func TestTheOrderDoesNotMatter(t *testing.T) {
	loans := map[string]int{"Dune": 4, "Emma": 4, "Heidi": 1}
	for range 2000 {
		if got := MostLoans(loans); got != 4 {
			t.Fatalf("MostLoans = %d", got)
		}
	}
}
