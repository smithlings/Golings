// Wrong: the length is asked first now, but two numbers are not enough to read the third.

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
		if len(numbers) > 1 && numbers[2] != "0" {
			return version, true
		}
	}
	return "", false
}
