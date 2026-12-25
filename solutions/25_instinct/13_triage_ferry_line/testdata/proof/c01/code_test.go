package c01

import "testing"

func TestTheFullestFerryKeepsSelling(t *testing.T) {
	for _, c := range []struct {
		crossing Crossing
		people   uint
		want     bool
	}{
		{Crossing{100, 97}, 3, true},
		{Crossing{100, 98}, 3, false},
		{Crossing{100, 100}, 1, false},
		{Crossing{100, 103}, 3, true}, // wrong
	} {
		if got := c.crossing.CanBook(c.people); got != c.want {
			t.Errorf("%+v, %d people: %v, want %v", c.crossing, c.people, got, c.want)
		}
	}
	full := Crossing{100, 103}
	if free := uint64(full.Seats - full.Booked); free != 18446744073709551613 {
		t.Errorf("%d seats free", free)
	}
}
