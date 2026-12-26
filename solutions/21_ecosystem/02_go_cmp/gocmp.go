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
// Done when:
//
//   - Same and Diff use github.com/google/go-cmp/cmp.
//   - Same treats two Profile values as equal when they differ only in
//     UpdatedAt, or in nil versus empty Tags or Settings.
//   - Any other difference makes them unequal.
//   - Diff returns "" for profiles that Same accepts, and otherwise a -want
//     +got report with the values that differ.
package gocmp

import (
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type Profile struct {
	Handle    string
	Name      string
	Tags      []string
	Settings  map[string]string
	UpdatedAt time.Time
}

var profileOpts = cmp.Options{
	cmpopts.IgnoreFields(Profile{}, "UpdatedAt"),
	cmpopts.EquateEmpty(),
}

func Same(a, b Profile) bool {
	return cmp.Equal(a, b, profileOpts)
}

func Diff(want, got Profile) string {
	return cmp.Diff(want, got, profileOpts)
}
