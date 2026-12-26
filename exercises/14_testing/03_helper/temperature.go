//go:build !mutant

package temperature

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseCelsius parses a reading like "21.5C" or "-3C".
func ParseCelsius(reading string) (float64, error) {
	number, ok := strings.CutSuffix(reading, "C")
	if !ok {
		return 0, fmt.Errorf("reading %q: missing C suffix", reading)
	}
	return strconv.ParseFloat(number, 64)
}
