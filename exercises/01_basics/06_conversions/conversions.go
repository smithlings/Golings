// I AM NOT DONE

// Go never converts between types implicitly. Numbers convert with T(x):
// float64(n), int(f). Text to and from numbers goes through strconv:
//
//	strconv.FormatInt(255, 16)            // "ff": an int64 as base-16 text
//	ok, err := strconv.ParseBool("maybe") // err != nil
//
// Always handle the error. A failed parse returns a zero value, which looks
// like a real answer. Base 10 has shorter names for these two conversions.
//
// TODO:
//  1. Fix Label so a port of 8080 gives "port 8080".
//  2. Fix ParsePort so it returns an error for text that is not a number,
//     instead of ignoring it.
//  3. Fix Average so Average(1, 2) is 1.5.
//
// Done when: Label(8080) is "port 8080", ParsePort("443") is 443, nil
// while ParsePort("https") returns an error, and Average(1, 2) is 1.5.
package conversions

import (
	"fmt"
	"strconv"
)

func Label(port int) string {
	return "port " + string(rune(port))
}

func ParsePort(s string) (int, error) {
	n, _ := strconv.Atoi(s)
	return n, nil
}

func Average(a, b int) float64 {
	return float64((a + b) / 2)
}

var _ = fmt.Sprint
