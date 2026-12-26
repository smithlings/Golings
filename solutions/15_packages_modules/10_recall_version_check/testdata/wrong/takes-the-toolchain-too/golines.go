// Wrong: looks for a go and a number anywhere at the start of a line. The toolchain line names the Go that the author likes to use, and nobody else needs it.

package golines

import "regexp"

var goLine = regexp.MustCompile(`(?m)^[a-z \t]*go\s*(\d+\.\d+\.[1-9]\d*)`)

// PatchRelease returns the version in the go line of a go.mod if it is a patch
// release.
func PatchRelease(gomod string) (version string, ok bool) {
	m := goLine.FindStringSubmatch(gomod)
	if m == nil {
		return "", false
	}
	return m[1], true
}
