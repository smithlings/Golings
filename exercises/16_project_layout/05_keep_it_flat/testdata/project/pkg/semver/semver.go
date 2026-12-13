// Package semver parses and compares semantic versions such as v1.4.2.
package semver

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/acme/semver/constants"
	"github.com/acme/semver/interfaces"
	"github.com/acme/semver/internal/helpers"
	"github.com/acme/semver/models"
)

// Parse reads a version written as vMAJOR.MINOR.PATCH.
func Parse(s string) (models.Version, error) {
	parts := strings.Split(strings.TrimPrefix(s, constants.Prefix), ".")
	if !strings.HasPrefix(s, constants.Prefix) || len(parts) != constants.Parts {
		return models.Version{}, fmt.Errorf("semver: %q is not vMAJOR.MINOR.PATCH", s)
	}
	var nums [constants.Parts]int
	for i, p := range parts {
		n, ok := helpers.ToInt(p)
		if !ok {
			return models.Version{}, fmt.Errorf("semver: %q: bad number %q", s, p)
		}
		nums[i] = n
	}
	return models.Version{Major: nums[0], Minor: nums[1], Patch: nums[2]}, nil
}

// DefaultComparer orders versions by major, minor, then patch.
type DefaultComparer struct{}

var _ interfaces.Comparer = DefaultComparer{}

// Compare returns -1, 0 or +1 as a sorts before, with or after b.
func (DefaultComparer) Compare(a, b models.Version) int {
	return cmp.Or(cmp.Compare(a.Major, b.Major), cmp.Compare(a.Minor, b.Minor), cmp.Compare(a.Patch, b.Patch))
}
