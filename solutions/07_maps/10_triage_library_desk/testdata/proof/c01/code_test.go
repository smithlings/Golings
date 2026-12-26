package c01

import "testing"

func TestATieHasTwoWinners(t *testing.T) {
	loans := map[string]int{"Dune": 4, "Emma": 4, "Heidi": 1}
	won := map[string]int{}
	for range 2000 {
		won[MostLoaned(loans)]++
	}
	if won["Dune"] == 0 || won["Emma"] == 0 || won["Heidi"] > 0 {
		t.Errorf("winners %v, want both Dune and Emma", won)
	}
}
