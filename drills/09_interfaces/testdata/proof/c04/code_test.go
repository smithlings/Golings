package c04

import (
	"slices"
	"testing"

	"github.com/smithlings/golings/drills/09_interfaces/testdata/proof/c04/plain"
	"github.com/smithlings/golings/drills/09_interfaces/testdata/proof/c04/pointer"
)

func TestResultType(t *testing.T) {
	a := plain.Inspect([]plain.Lift{{Name: "north"}, {Name: "south", Part: "door"}})
	if !slices.Equal(a, []string{"south"}) {
		t.Errorf("error: %v", a)
	}
	b := pointer.Inspect([]pointer.Lift{{Name: "north"}, {Name: "south", Part: "door"}})
	if !slices.Equal(b, []string{"north", "south"}) {
		t.Errorf("*Fault: %v", b)
	}
}
