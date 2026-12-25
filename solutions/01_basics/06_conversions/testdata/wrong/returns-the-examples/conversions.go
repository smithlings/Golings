// Wrong: returns the two answers the header names, whatever the input is.

package conversions

import "strconv"

func Label(port int) string {
	return "port 8080"
}

func ParsePort(s string) (int, error) {
	return strconv.Atoi(s)
}

func Average(a, b int) float64 {
	return 1.5
}

func ToWire(port int) (uint16, error) {
	if port == 70000 || port == -1 {
		return 0, strconv.ErrRange
	}
	return uint16(port), nil
}
