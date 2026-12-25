package c01

import (
	"reflect"
	"testing"

	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c01/after"
	"github.com/smithlings/golings/drills/22_library_design/testdata/proof/c01/before"
)

func TestSameType(t *testing.T) {
	if b, a := reflect.TypeOf(before.Next), reflect.TypeOf(after.Next); a != b {
		t.Errorf("%v is now %v", b, a)
	}
	f := before.Next
	f = after.Next // assignable, so callers keep compiling
	_ = f
}
