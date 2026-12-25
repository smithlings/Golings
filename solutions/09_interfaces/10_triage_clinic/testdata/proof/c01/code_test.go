package c01

import (
	"maps"
	"testing"
)

func TestTheCallerSeesTheCounts(t *testing.T) {
	tally := Tally{}
	CountVisits([]string{"checkup", "vaccination", "checkup"}, tally)
	if want := (Tally{"checkup": 2, "vaccination": 1}); !maps.Equal(tally, want) {
		t.Errorf("tally = %v, want %v", tally, want)
	}
}
