//go:build mutant

package temperature

import (
	"strconv"
	"strings"
)

// Mutant: drops the sign and the fraction.
func ParseCelsius(reading string) (float64, error) {
	number, _ := strings.CutSuffix(reading, "C")
	number, _, _ = strings.Cut(strings.TrimPrefix(number, "-"), ".")
	n, err := strconv.Atoi(number)
	return float64(n), err
}
