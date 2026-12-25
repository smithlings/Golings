package c04

import "testing"

func TestChangesThisYearToo(t *testing.T) {
	plan := map[string][]string{"Monday": {"Tom", "Ana"}, "Friday": {"Ana"}}
	next := NextYear(plan)
	if next["Monday"][0] != "Ines" || plan["Monday"][0] != "Ines" {
		t.Errorf("next %v, this year %v, want Ines in both", next, plan)
	}
}
