package c07

import "testing"

func TestOfferIsLost(t *testing.T) {
	var s Swap
	s.Offer("peas", 2)
	if got := s.Bags("peas"); got != 0 {
		t.Errorf("bags = %d, want the offer lost", got)
	}
	s = Swap{offers: map[string]int{}}
	s.Offer("peas", 2)
	if got := s.Bags("peas"); got != 2 {
		t.Errorf("bags = %d with a map", got)
	}
}
