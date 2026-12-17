// I AM NOT DONE

// The strings package covers most text chores. Check it before you write
// index arithmetic or a regexp.
//
//	strings.Fields("  go   vet  ./... ")     // ["go" "vet" "./..."]: splits on any run of spaces
//	strings.Split("a  b", " ")               // ["a" "" "b"]: one cut per separator
//	k, v, ok := strings.Cut("Accept: */*", ":") // split once, and say if found
//	for line := range strings.Lines(text) {} // Go 1.24: each line, newline kept
//
// Use Split for real separators, such as commas or path slashes, and Fields
// for words separated by whitespace. Cut replaces strings.Index followed by
// slicing, which is where off-by-one bugs tend to appear.
//
// TODO:
//  1. Fix Words so runs of spaces and tabs do not produce empty words.
//  2. Rewrite ParseHeader with strings.Cut and strings.TrimSpace: the value
//     may itself contain ':' (a URL), and a line without ':' is not a header.
//
// Ask yourself: What does Split return for an empty field, and when would you
// use Fields instead?
package stringstoolkit

import "strings"

func Words(s string) []string {
	return strings.Split(s, " ")
}

// ParseHeader splits "Name: value" into its trimmed parts.
func ParseHeader(line string) (name, value string, ok bool) {
	parts := strings.Split(line, ":")
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}
