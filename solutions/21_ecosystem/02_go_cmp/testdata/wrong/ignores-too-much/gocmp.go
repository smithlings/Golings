// Wrong: ignores Handle and Settings along with UpdatedAt.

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
	cmpopts.IgnoreFields(Profile{}, "UpdatedAt", "Handle", "Settings"),
	cmpopts.EquateEmpty(),
}

func Same(a, b Profile) bool {
	return cmp.Equal(a, b, profileOpts)
}

func Diff(want, got Profile) string {
	return cmp.Diff(want, got, profileOpts)
}
