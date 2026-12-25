// Wrong: escapes the backslash, but ranging over runes turns an invalid byte into U+FFFD.

package fuzzfoundit

import "strings"

// escaper writes \ as \\ and , as \, so Decode can tell a field's own
// characters from the separator.
var escaper = strings.NewReplacer(`\`, `\\`, ",", `\,`)

// Encode joins the fields of one audit log record with commas. A comma
// inside a field is written as \, so Decode can tell it from a separator.
func Encode(fields []string) string {
	escaped := make([]string, len(fields))
	for i, f := range fields {
		escaped[i] = escaper.Replace(f)
	}
	return strings.Join(escaped, ",")
}

// Decode splits a line written by Encode back into its fields.
func Decode(line string) []string {
	var fields []string
	var cur strings.Builder
	escaped := false
	for _, b := range line {
		switch {
		case escaped:
			cur.WriteRune(b)
			escaped = false
		case b == '\\':
			escaped = true
		case b == ',':
			fields = append(fields, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(b)
		}
	}
	return append(fields, cur.String())
}
