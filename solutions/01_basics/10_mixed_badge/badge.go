// Mixed: variables, strings, conversions and the error-as-value habit.
//
// A badge line looks like "name:level", for example "ada:3". Parse it and
// render it. A line with no colon is malformed, and so is a level that is
// not a number.
//
// %q in a format string prints a quoted string, handy in error messages:
//
//	fmt.Errorf("no team %q", "red") // an error with the text: no team "red"
//	strings.ToUpper("red")          // "RED"
//
// TODO: implement Badge so that
//   - "ada:3"  returns "ADA (level 3)", nil
//   - "ada"    returns an error that mentions the input, quoted
//   - "ada:x"  returns an error: return the error you got
//
// Done when: Badge("ada:3") returns "ADA (level 3)", nil, and Badge
// returns an error for "ada", "ada:x" and "", quoting the input for "ada".
package badge

import (
	"fmt"
	"strconv"
	"strings"
)

func Badge(line string) (string, error) {
	name, raw, ok := strings.Cut(line, ":")
	if !ok {
		return "", fmt.Errorf("badge %q: missing ':'", line)
	}
	level, err := strconv.Atoi(raw)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (level %d)", strings.ToUpper(name), level), nil
}
