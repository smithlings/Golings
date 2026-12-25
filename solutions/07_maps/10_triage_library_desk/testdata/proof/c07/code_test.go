package c07

import (
	"fmt"
	"testing"
)

func TestTheFirstJoinPanics(t *testing.T) {
	b := OpenBranch("Harbour")
	if got := b.Position("Dune"); got != 1 {
		t.Errorf("Position = %d", got)
	}
	defer func() {
		if p := fmt.Sprint(recover()); p != "assignment to entry in nil map" {
			t.Errorf("Join: %s", p)
		}
	}()
	b.Join("Dune", "ana")
}
