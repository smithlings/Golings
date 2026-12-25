package c07

import (
	"slices"
	"testing"
)

func TestTheNeighbourStays(t *testing.T) {
	s := Shelf[string]{games: []string{"Chess", "Go", "Ludo"}}
	s.RemoveLent(func(g string) bool { return g != "Ludo" })
	if !slices.Equal(s.games, []string{"Go", "Ludo"}) {
		t.Errorf("%q", s.games)
	}
	s = Shelf[string]{games: []string{"Chess", "Go", "Ludo"}}
	s.RemoveLent(func(g string) bool { return g == "Go" })
	if !slices.Equal(s.games, []string{"Chess", "Ludo"}) {
		t.Errorf("one lent game: %q", s.games)
	}
}
