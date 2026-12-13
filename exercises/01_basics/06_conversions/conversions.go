// I AM NOT DONE

// Go never converts between types implicitly. Numbers convert with T(x):
// float64(n), int(f) (which truncates toward zero).
//
// Strings are different: string(65) is "A", the rune with code 65, not
// "65". Text to and from numbers goes through strconv:
//
//	strconv.Itoa(65)          // "65"
//	n, err := strconv.Atoi(s) // err != nil when s is not a number
//
// Always handle the error. A failed Atoi returns 0, which looks like a
// real answer.
//
// TODO:
//  1. Fix Label so a port of 8080 gives "port 8080".
//  2. Fix ParsePort so it returns an error for text that is not a number,
//     instead of ignoring it.
//  3. Fix Average so it does not truncate: Average(1, 2) is 1.5.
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
