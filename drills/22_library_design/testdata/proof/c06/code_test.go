package c06

import (
	"reflect"
	"testing"

	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c06/after"
	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c06/before"
)

func TestOldFieldsAreThere(t *testing.T) {
	now := reflect.TypeFor[after.Tide]()
	for f := range reflect.TypeFor[before.Tide]().Fields() {
		if g, ok := now.FieldByName(f.Name); !ok || g.Type != f.Type {
			t.Errorf("%s has changed", f.Name)
		}
	}
}
