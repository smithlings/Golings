package c07

import "testing"

func TestOneOfTwoNeighboursStays(t *testing.T) {
	got := ReleaseLate([]Reservation{{"Ana", false}, {"Ida", true}, {"Max", true}, {"Tom", false}})
	if len(got) != 3 || got[0].Name != "Ana" || got[1].Name != "Max" || got[2].Name != "Tom" {
		t.Errorf("got %v, want Max still there", got)
	}
	got = ReleaseLate([]Reservation{{"Ana", false}, {"Ida", true}, {"Tom", false}})
	if len(got) != 2 || got[0].Name != "Ana" || got[1].Name != "Tom" {
		t.Errorf("a single late one: %v", got)
	}
}
