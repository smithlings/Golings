// The strings package covers most text chores. Check it before you write
// index arithmetic or a regexp.
//
//	strings.Fields(" go \t vet\n")  // ["go" "vet"]: any run of white space
//	strings.Split("a,,b", ",")      // ["a" "" "b"]: one cut per separator
//	b, a, ok := strings.Cut("v1.2.3", ".") // "v1", "2.3", true: first match
//	for line := range strings.Lines(text) {} // Go 1.24: each line, newline kept
//
// Ask yourself: What does Split do with two spaces in a row, or with the
// colon inside a URL?
//
// Done when: Words splits on any run of spaces and tabs with no empty words,
// and ParseHeader returns the trimmed name and value, keeps any ':' in the
// value (a URL), and returns "", "", false for a line without ':'.
package stringstoolkit

import "strings"

func Words(s string) []string {
	return strings.Fields(s)
}

// ParseHeader splits "Name: value" into its trimmed parts.
func ParseHeader(line string) (name, value string, ok bool) {
	name, value, ok = strings.Cut(line, ":")
	if !ok {
		return "", "", false
	}
	return strings.TrimSpace(name), strings.TrimSpace(value), true
}
