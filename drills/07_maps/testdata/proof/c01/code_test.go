package c01

import (
	"maps"
	"slices"
	"testing"
)

func TestRows(t *testing.T) {
	got := Rows([]Plot{{1, "Mia"}, {2, "Ben"}, {1, "Adam"}})
	want := map[int][]string{1: {"Mia", "Adam"}, 2: {"Ben"}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v", got)
	}
}
