package c09

import (
	"errors"
	"testing"

	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c09/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c09/old"
)

func TestTheComparisonDecides(t *testing.T) {
	_, a := new(last.Client).Find("17")
	_, b := new(next.Client).Find("17")
	if a != last.ErrNotFound || !errors.Is(a, last.ErrNotFound) {
		t.Errorf("1.4.0: %v, want it to match both ways", a)
	}
	if b == next.ErrNotFound || !errors.Is(b, next.ErrNotFound) {
		t.Errorf("the change: %v, want it to match with errors.Is only", b)
	}
}
