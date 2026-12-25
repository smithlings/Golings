package c06

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/api"
)

const shop = `package shop

import "parcel"

type driver struct{}

func (driver) Name() string                 { return "Joe" }
func (driver) Price(grams int) (int, error) { return 300, nil }

var _ = parcel.Register(driver{})`

func TestTheDriverIsNoCarrierAnyMore(t *testing.T) {
	if err := api.Compile("old", shop); err != nil {
		t.Errorf("1.4.0: %v", err)
	}
	if err := api.Compile("new", shop); err == nil || !strings.Contains(err.Error(), "missing method MaxGrams") {
		t.Errorf("the change: %v, want a missing method", err)
	}
}
