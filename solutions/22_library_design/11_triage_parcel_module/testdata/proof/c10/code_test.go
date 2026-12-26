package c10

import (
	"testing"

	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c10/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c10/old"
)

func TestGoodLabelsAreRefused(t *testing.T) {
	const good, bad = "1236", "1237"
	var err error
	if err = last.Check(good); err != nil {
		t.Errorf("1.4.0, good label: %v", err)
	}
	if err = last.Check(bad); err == nil {
		t.Error("1.4.0, bad label: no error")
	}
	if err = next.Check(good); err == nil {
		t.Error("the change, good label: nil, want the typed nil")
	}
	if err := next.Check(good); err != nil {
		t.Errorf("the change with := %v", err)
	}
}
