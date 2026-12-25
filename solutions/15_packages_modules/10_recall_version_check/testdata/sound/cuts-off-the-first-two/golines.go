// Sound: cuts the version at its dots, one by one. Cut says whether there was a dot, so no index can be out of range.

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
		_, rest, _ := strings.Cut(version, ".")
		_, patch, ok := strings.Cut(rest, ".")
		if ok && patch != "0" {
			return version, true
		}
	}
	return "", false
}
