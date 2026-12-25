package c05

import "testing"

func TestNilAndZero(t *testing.T) {
	if got := LateFee(nil, "novel"); got != 25 {
		t.Errorf("without special fees: %d", got)
	}
	special := map[string]int{"picture book": 0, "film": 100}
	for kind, want := range map[string]int{"picture book": 0, "film": 100, "novel": 25} {
		if got := LateFee(special, kind); got != want {
			t.Errorf("LateFee(%q) = %d, want %d", kind, got, want)
		}
	}
}
