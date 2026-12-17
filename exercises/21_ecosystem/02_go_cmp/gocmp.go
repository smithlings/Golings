// I AM NOT DONE

// github.com/google/go-cmp/cmp compares values in tests and reports the
// difference field by field. Its documentation calls it a safer
// alternative to reflect.DeepEqual. Options say what counts as equal
// (cmpopts is github.com/google/go-cmp/cmp/cmpopts):
//
//	cmp.Equal(want, got, cmpopts.SortSlices(less))
//	cmp.Diff(want, got, opts...) // "" when equal, a readable -want +got diff otherwise
//
// Browse cmpopts for the option that fits each rule.
//
// Ask yourself: Which differences should be ignored, and which should still
// fail the test?
//
// Done when: using github.com/google/go-cmp/cmp, Same treats two Profile values as equal when they differ only
// in UpdatedAt or in nil versus empty Tags or Settings, and not otherwise;
// and Diff returns "" for profiles Same accepts, or a -want +got report
// showing the differing values.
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
