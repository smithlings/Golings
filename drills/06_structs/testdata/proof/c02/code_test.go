package c02

import (
	"slices"
	"testing"
)

func TestSortingChangesTheTeam(t *testing.T) {
	team := &Team{players: []string{"Zoe", "Adam", "Mia"}}
	slices.Sort(team.Players())
	if got := team.Board(1); got != "Adam" {
		t.Errorf("board 1 = %s, want the wrong Adam", got)
	}
}
