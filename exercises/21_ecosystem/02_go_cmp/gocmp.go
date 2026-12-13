// I AM NOT DONE

// github.com/google/go-cmp/cmp compares values in tests and reports the
// difference field by field. Its documentation describes it as a safer
// alternative to reflect.DeepEqual, which is too strict for tests:
//
//   - a nil slice and an empty slice are different to DeepEqual
//   - time.Time values for the same instant can differ in their internals
//   - there is no way to ignore a field such as a timestamp
//
// cmp has an option for each case (cmpopts is
// github.com/google/go-cmp/cmp/cmpopts):
//
//	cmp.Equal(want, got, cmpopts.EquateEmpty(), cmpopts.IgnoreFields(Order{}, "PlacedAt"))
//	cmp.Diff(want, got, opts...) // "" when equal, a readable -want +got diff otherwise
//
// For simple values, == and slices.Equal are enough. cmp pays off on nested
// structs.
//
// TODO:
//  1. Make Same ignore UpdatedAt and treat nil and empty Tags or Settings as
//     equal.
//  2. Make Diff return "" for equal profiles (same rules) and a cmp.Diff
//     report otherwise.
package gocmp

import (
	"fmt"
	"reflect"
	"time"
)

type Profile struct {
	Handle    string
	Name      string
	Tags      []string
	Settings  map[string]string
	UpdatedAt time.Time
}

func Same(a, b Profile) bool {
	return reflect.DeepEqual(a, b)
}

func Diff(want, got Profile) string {
	if Same(want, got) {
		return ""
	}
	return fmt.Sprintf("%+v != %+v", want, got)
}
