package c05

import (
	"reflect"
	"testing"

	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c05/after"
	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c05/before"
)

func TestCallsWorkAndTheFieldDoesNot(t *testing.T) {
	if len(before.Heights("Hull")) != len(after.Heights("Hull")) {
		t.Error("the plain call has changed")
	}
	field := reflect.TypeFor[func(port string) []float64]()
	if !reflect.TypeOf(before.Heights).AssignableTo(field) {
		t.Error("the old function does not fit the field")
	}
	if reflect.TypeOf(after.Heights).AssignableTo(field) {
		t.Error("the new function fits the field")
	}
}
