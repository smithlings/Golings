// Wrong: a tab may stand between go and the version, and then the line is not found.

package golines

import "strings"

// PatchRelease returns the version in the go line of a go.mod if it is a patch
// release.
func PatchRelease(gomod string) (version string, ok bool) {
	for line := range strings.Lines(gomod) {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.TrimSpace(line)
		version, found := strings.CutPrefix(fields, "go ")
		if !found {
			continue
		}
		numbers := strings.Split(version, ".")
		if len(numbers) > 2 && numbers[2] != "0" {
			return version, true
		}
	}
	return "", false
}
