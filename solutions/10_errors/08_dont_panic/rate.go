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
// TODO:
//  1. Change ParseRate to return (int, error) instead of panicking.
//  2. Add MustParseRate(s string) int, which calls ParseRate and panics if
//     it fails. Use it for DefaultRate.
package rate

import (
	"fmt"
	"strconv"
	"strings"
)

// DefaultRate is the requests-per-second limit when none is configured.
var DefaultRate = MustParseRate("100/s")

// ParseRate parses a rate such as "250/s" into requests per second.
func ParseRate(s string) (int, error) {
	n, unit, ok := strings.Cut(s, "/")
	if !ok || unit != "s" {
		return 0, fmt.Errorf("rate %q: want <number>/s", s)
	}
	v, err := strconv.Atoi(n)
	if err != nil {
		return 0, fmt.Errorf("rate %q: %w", s, err)
	}
	return v, nil
}

// MustParseRate is ParseRate for rates written in the source code. It panics
// on failure, because then the program itself is wrong.
func MustParseRate(s string) int {
	v, err := ParseRate(s)
	if err != nil {
		panic(err)
	}
	return v
}
