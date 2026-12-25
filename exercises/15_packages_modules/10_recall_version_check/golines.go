// I AM NOT DONE

// The go line in a go.mod names the oldest release of Go that can build the
// module. With "go 1.27.3" in a library, everybody who has 1.27.2 must first get
// another Go, and often nobody meant that: a tool wrote down the release that the
// author had. So a check on the build server warns about such libraries.
//
// It has done so for a year. This week the older libraries were added to its list,
// and since then the check crashes in the middle of the list and never gets to the rest.
//
// Done when: PatchRelease, given the text of a go.mod,
//
//   - returns the version of the go line and true if that version has a third number
//     other than 0, such as 1.27.3 or 1.27.10.
//   - returns "" and false for every other version, such as 1.27.0, 1.27 or 1.27rc1,
//     and if there is no go line.
//   - ignores a comment behind the version, and any other line, such as toolchain.
//
// Spaces and tabs may stand around the version. Every version in the list looks like
// one of these five. Go has no release candidates such as 1.27.3rc1.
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
		if numbers[2] != "0" && len(numbers) > 2 {
			return version, true
		}
	}
	return "", false
}
