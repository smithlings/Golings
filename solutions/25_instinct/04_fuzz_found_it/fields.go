// Someone ran `go test -fuzz=FuzzRoundTrip` on this package overnight. The
// fuzzer mutates inputs until the fuzz target fails, then saves the input
// under testdata/fuzz/FuzzRoundTrip/ and stops. From then on a plain
// `go test` replays every saved file as a seed, so the failure stays
// until the code is fixed. A corpus file is plain text:
//
//	go test fuzz v1
//	string("first argument")
//
// Read the saved input before you read the code, and run it alone with -run so
// that the output is about this one case.
//
// Done when: any fields, whatever bytes they contain, valid UTF-8 or not,
// come back from Decode(Encode(fields)) unchanged, and Encode still writes the lines the
// table in TestEncode expects.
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
	for i := range len(line) {
		b := line[i] // bytes, not runes: a field need not be valid UTF-8
		switch {
		case escaped:
			cur.WriteByte(b)
			escaped = false
		case b == '\\':
			escaped = true
		case b == ',':
			fields = append(fields, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(b)
		}
	}
	return append(fields, cur.String())
}
