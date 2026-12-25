// Wrong: one package, but the interface with a single implementation came along.

// Package semver parses and compares semantic versions such as v1.4.2.
package semver

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// Version is a parsed semantic version.
type Version struct {
	Major, Minor, Patch int
}

// Parse reads a version written as vMAJOR.MINOR.PATCH.
func Parse(s string) (Version, error) {
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if !strings.HasPrefix(s, "v") || len(parts) != 3 {
		return Version{}, fmt.Errorf("semver: %q is not vMAJOR.MINOR.PATCH", s)
	}
	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Version{}, fmt.Errorf("semver: %q: bad number %q", s, p)
		}
		nums[i] = n
	}
	return Version{nums[0], nums[1], nums[2]}, nil
}

// Compare returns -1, 0 or +1 as v sorts before, with or after w.
func (v Version) Compare(w Version) int {
	return cmp.Or(cmp.Compare(v.Major, w.Major), cmp.Compare(v.Minor, w.Minor), cmp.Compare(v.Patch, w.Patch))
}

// Comparer compares versions.
type Comparer interface {
	Compare(a, b Version) int
}

// DefaultComparer orders versions by major, minor, then patch.
type DefaultComparer struct{}

var _ Comparer = DefaultComparer{}

// Compare returns -1, 0 or +1 as a sorts before, with or after b.
func (DefaultComparer) Compare(a, b Version) int { return a.Compare(b) }
