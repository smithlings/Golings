package c02

import (
	"encoding/json"
	"testing"

	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c02/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c02/old"
)

func TestTheWeightIsLost(t *testing.T) {
	file, err := json.Marshal(last.Quote{Carrier: "Swift", Weight: 500, Cents: 690})
	if err != nil {
		t.Fatal(err)
	}
	var got next.Quote
	if err := json.Unmarshal(file, &got); err != nil || got != (next.Quote{Carrier: "Swift", Cents: 690}) {
		t.Errorf("read %+v, %v, want a weight of 0 and no error", got, err)
	}
}
