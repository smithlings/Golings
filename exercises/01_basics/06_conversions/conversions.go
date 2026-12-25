// I AM NOT DONE

// Go never converts between types implicitly. Numbers convert with T(x):
// float64(n), int(f). Text to and from numbers goes through strconv:
//
//	strconv.FormatInt(255, 16)            // "ff": an int64 as base-16 text
//	ok, err := strconv.ParseBool("maybe") // err != nil
//
// Always handle the error. A failed parse also returns a number, which looks like a
// real answer and which you must not use. For an int in base 10 there are two shorter
// names, strconv.Itoa (to text) and strconv.Atoi (from text).
//
// TODO:
//  1. Fix Label so a port of 8080 gives "port 8080".
//  2. Fix ParsePort so it returns an error for text that is not a number,
//     instead of ignoring it.
//  3. Fix Average so Average(1, 2) is 1.5.
//  4. Fix ToWire. A uint16 holds 0 to 65535, and a conversion never fails: it
//     drops the bits that do not fit. Check the number before you convert it.
//     || means "or": if hour < 0 || hour > 23 { ... } runs for -1 and for 24.
//
// Done when:
//
//   - Label(8080) is "port 8080".
//   - ParsePort("443") is 443, nil, and ParsePort("0") is 0, nil.
//   - ParsePort returns an error for "https", and for a number with too many
//     digits for an int.
//   - Average(1, 2) is 1.5.
//   - ToWire returns the port as a uint16, or 0 and an error when the number does
//     not fit.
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

// ToWire converts a port to the two bytes that a network packet has for it.
func ToWire(port int) (uint16, error) {
	if port == 0 {
		return 0, fmt.Errorf("port %d does not fit in 16 bits", port)
	}
	return uint16(port), nil
}
