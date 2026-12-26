// Wrong: a uint16 is never above 65535, so this check never fires.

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
	return strconv.Atoi(s)
}

func Average(a, b int) float64 {
	return float64(a+b) / 2
}

// ToWire converts a port to the two bytes that a network packet has for it.
func ToWire(port int) (uint16, error) {
	wire := uint16(port)
	if wire > math.MaxUint16 {
		return 0, fmt.Errorf("port %d does not fit in 16 bits", port)
	}
	return wire, nil
}
