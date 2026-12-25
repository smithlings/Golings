package c07

import (
	"testing"

	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c07/after"
	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c07/before"
)

func TestStoredNumber(t *testing.T) {
	stored := int(before.High)
	if after.Kind(stored) != after.Middle {
		t.Errorf("a stored high tide is now %d", after.Kind(stored))
	}
}
