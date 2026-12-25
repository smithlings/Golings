// In Python a parser raises an exception deep in a helper and a try/except
// at the top turns it into an error. The Go version is panic plus a recover
// that catches it, and it has the same weakness as a bare except: it also
// catches the failures nobody planned.
//
// Go keeps panic for bugs, states the program should never reach. Bad input
// is not a bug; it is an error, returned from each function that can meet
// it and checked by its caller. strconv shows the shape: every Parse
// function returns an error, and none of them panics on what you pass.
// The few standard functions that do panic on bad input are named Must and
// meant for values fixed at compile time.
//
// Done when: ParseSize gives every input in the test table its size, or an
// error for bad input, which includes a size too big for an int64, and size.go uses neither panic nor recover.
package size

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var units = map[string]int64{"": 1, "B": 1, "KB": 1 << 10, "MB": 1 << 20, "GB": 1 << 30}

// ParseSize reads a size such as "512", "10KB" or "2GB" and returns bytes.
func ParseSize(s string) (int64, error) {
	n, err := parse(s)
	if err != nil {
		return 0, fmt.Errorf("size %q: %w", s, err)
	}
	return n, nil
}

func parse(s string) (int64, error) {
	digits := strings.TrimLeft(s, "0123456789")
	i := len(s) - len(digits)
	if i == 0 {
		return 0, errors.New("no number")
	}
	num, err := strconv.ParseInt(s[:i], 10, 64)
	if err != nil {
		return 0, err
	}
	unit, ok := units[s[i:]]
	if !ok {
		return 0, fmt.Errorf("unknown unit %q", s[i:])
	}
	if num > math.MaxInt64/unit {
		return 0, errors.New("too big")
	}
	return num * unit, nil
}
