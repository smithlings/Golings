package c10

import (
	"slices"
	"testing"
)

func TestReadsLater(t *testing.T) {
	games := []string{"Chess", "Go"}
	poster := Capitals(games)
	games[0] = "Ludo"
	if got := slices.Collect(poster); got[0] != "LUDO" {
		t.Errorf("%q", got)
	}
}
