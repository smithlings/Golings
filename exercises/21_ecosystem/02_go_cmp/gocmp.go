// I AM NOT DONE

// github.com/google/go-cmp/cmp compares values in tests and reports the
// difference field by field. Its documentation calls it a safer
// alternative to reflect.DeepEqual. Options say what counts as equal
// (cmpopts is github.com/google/go-cmp/cmp/cmpopts):
//
//	cmp.Equal(want, got, cmpopts.EquateEmpty(), cmpopts.IgnoreFields(Order{}, "PlacedAt"))
//	cmp.Diff(want, got, opts...) // "" when equal, a readable -want +got diff otherwise
//
// TODO:
//  1. Make Same ignore UpdatedAt and treat nil and empty Tags or Settings as
//     equal.
//  2. Make Diff return "" for equal profiles (same rules) and a cmp.Diff
//     report otherwise.
//
// Ask yourself: Which differences should be ignored, and which should still
// fail the test?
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
