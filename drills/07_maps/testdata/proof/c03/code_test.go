package c03

import (
	"slices"
	"testing"
)

func TestOrderStays(t *testing.T) {
	team := ParseTeam("Zoe,Adam,Mia,Ben")
	slices.Sort(team.First(4))
	_ = append(team.First(1), "Eve")
	if got := team.First(4); !slices.Equal(got, []string{"Zoe", "Adam", "Mia", "Ben"}) {
		t.Errorf("team = %v", got)
	}
}
