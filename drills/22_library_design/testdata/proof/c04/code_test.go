package c04

import (
	"errors"
	"testing"

	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c04/after"
	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c04/before"
)

func TestTwoWaysToCompare(t *testing.T) {
	_, old := before.Find("Atlantis")
	_, now := after.Find("Atlantis")
	if old != before.ErrNoPort || !errors.Is(old, before.ErrNoPort) {
		t.Error("the old version does not fit both ways")
	}
	if now == after.ErrNoPort || !errors.Is(now, after.ErrNoPort) {
		t.Error("the new version should fit errors.Is only")
	}
}
