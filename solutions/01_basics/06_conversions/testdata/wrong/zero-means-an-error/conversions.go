// Wrong: "0" is a number too, and a number that is too big does not give 0.

package conversions

import (
	"fmt"
	"math"
	"strconv"
)

func Label(port int) string {
	return "port " + strconv.Itoa(port)
}

func ParsePort(s string) (int, error) {
	n, _ := strconv.Atoi(s)
	if n == 0 {
		return 0, fmt.Errorf("%q is not a number", s)
	}
	return n, nil
}

func Average(a, b int) float64 {
	return float64(a+b) / 2
}

// ToWire converts a port to the two bytes that a network packet has for it.
func ToWire(port int) (uint16, error) {
	if port < 0 || port > math.MaxUint16 {
		return 0, fmt.Errorf("port %d does not fit in 16 bits", port)
	}
	return uint16(port), nil
}
