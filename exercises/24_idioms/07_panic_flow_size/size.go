// I AM NOT DONE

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
	"fmt"
	"strconv"
)

var units = map[string]int64{"": 1, "B": 1, "KB": 1 << 10, "MB": 1 << 20, "GB": 1 << 30}

type badSize struct{ msg string }

// ParseSize reads a size such as "512", "10KB" or "2GB" and returns bytes.
func ParseSize(s string) (n int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			if b, ok := r.(badSize); ok {
				err = fmt.Errorf("size %q: %s", s, b.msg)
			}
		}
	}()
	return parse(s), nil
}

func parse(s string) int64 {
	i := 0
	for s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		panic(badSize{"no number"})
	}
	num, err := strconv.ParseInt(s[:i], 10, 64)
	if err != nil {
		panic(badSize{err.Error()})
	}
	unit, ok := units[s[i:]]
	if !ok {
		panic(badSize{"unknown unit " + s[i:]})
	}
	return num * unit
}
