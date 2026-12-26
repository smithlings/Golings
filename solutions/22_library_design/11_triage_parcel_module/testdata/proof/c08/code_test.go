package c08

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/api"
	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c08/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c08/old"
)

func TestTheFilesAreSafe(t *testing.T) {
	file, err := json.Marshal(last.Parcel{To: "Leeds", Weight: 500})
	if err != nil {
		t.Fatal(err)
	}
	var got next.Parcel
	if err := json.Unmarshal(file, &got); err != nil || got != (next.Parcel{To: "Leeds", Grams: 500}) {
		t.Errorf("read %+v, %v", got, err)
	}
}

func TestTheShopsDoNotCompile(t *testing.T) {
	const shop = `package shop

import "parcel"

var _ = parcel.Parcel{To: "Leeds", Weight: 500}`
	if err := api.Compile("old", shop); err != nil {
		t.Errorf("1.4.0: %v", err)
	}
	if err := api.Compile("new", shop); err == nil || !strings.Contains(err.Error(), "unknown field Weight") {
		t.Errorf("the change: %v, want an unknown field", err)
	}
}
