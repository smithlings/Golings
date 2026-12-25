// Wrong: 1.27.10 ends in 0 as well.

package golines

import "strings"

// PatchRelease returns the version in the go line of a go.mod if it is a patch
// release.
func PatchRelease(gomod string) (version string, ok bool) {
	for line := range strings.Lines(gomod) {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Join(strings.Fields(line), " ") // go.mod allows tabs as well
		version, found := strings.CutPrefix(fields, "go ")
		if !found {
			continue
		}
		numbers := strings.Split(version, ".")
		if len(numbers) > 2 && !strings.HasSuffix(version, "0") {
			return version, true
		}
	}
	return "", false
}
