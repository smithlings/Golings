package c02

import (
	"slices"
	"testing"
)

func TestKeepsTheOrderOfTheLoans(t *testing.T) {
	got := ByReader([]Loan{{"ana", "Heidi"}, {"tom", "Dune"}, {"ana", "Emma"}, {"ana", "Dune"}})
	if len(got) != 2 || !slices.Equal(got["ana"], []string{"Heidi", "Emma", "Dune"}) || !slices.Equal(got["tom"], []string{"Dune"}) {
		t.Errorf("got %v", got)
	}
}
