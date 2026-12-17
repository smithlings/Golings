// I AM NOT DONE

// panic is for bugs: a state the program should never reach. Bad input, a
// missing file or a refused connection are normal failures and come back as
// error values, because the caller can do something about them. A library
// that panics on bad input crashes every program that trusts it with user
// data.
//
// There is one accepted pattern: a Must helper, for values written in the
// source code and checked once at startup, where a failure is a bug.
// regexp.MustCompile and template.Must work this way:
//
//	var semver = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
//
// Done when: ParseRate returns (int, error), with an error instead of a
// panic for bad input, MustParseRate(s string) int panics on bad input, and
// DefaultRate is 100.
package rate

import (
	"strconv"
	"strings"
)

// DefaultRate is the requests-per-second limit when none is configured.
var DefaultRate = ParseRate("100/s")

// ParseRate parses a rate such as "250/s" into requests per second.
func ParseRate(s string) int {
	n, unit, ok := strings.Cut(s, "/")
	if !ok || unit != "s" {
		panic("bad rate: " + s)
	}
	v, err := strconv.Atoi(n)
	if err != nil {
		panic(err)
	}
	return v
}
