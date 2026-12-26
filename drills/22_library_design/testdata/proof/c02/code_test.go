package c02

import (
	"fmt"
	"testing"

	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c02/after"
	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c02/before"
)

func TestPrintedTide(t *testing.T) {
	if got := fmt.Sprintln(before.Tide{Hour: 6, Minute: 5, Metres: 3.2}); got != "06:05 3.2 m\n" {
		t.Errorf("before: %q", got)
	}
	if got := fmt.Sprintln(after.Tide{Hour: 6, Minute: 5, Metres: 3.2}); got != "{6 5 3.2}\n" {
		t.Errorf("after: %q", got)
	}
}
