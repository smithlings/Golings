// I AM NOT DONE

// Mixed: variables, strings, conversions and the error-as-value habit.
//
// A badge line looks like "name:level", for example "ada:3". Parse it and
// render it. strings.Cut splits on the first separator and tells you
// whether it was found:
//
//	verb, path, ok := strings.Cut("GET /health", " ") // "GET", "/health", true
//
// %q in a format string prints a quoted string, handy in error messages.
//
// TODO: implement Badge so that
//   - "ada:3"  returns "ADA (level 3)", nil
//   - "ada"    returns an error that mentions the input, quoted
//   - "ada:x"  returns an error (no wrapping yet, report it)
//
// The strings and strconv packages have what you need.
//
// Done when: Badge("ada:3") returns "ADA (level 3)", nil, and Badge
// returns an error for "ada", "ada:x" and "", quoting the input for "ada".
package badge

func Badge(line string) (string, error) {
	return "", nil
}
