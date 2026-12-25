package c02

import (
	"slices"
	"testing"
)

func TestNobodyIsLost(t *testing.T) {
	players := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}
	got := Tables(players, []string{"R1", "R2", "R3"})
	want := [][]string{{"a", "b", "c", "d", "R1"}, {"e", "f", "g", "h", "R2"}, {"i", "R3"}}
	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("got %q", got)
	}
}
