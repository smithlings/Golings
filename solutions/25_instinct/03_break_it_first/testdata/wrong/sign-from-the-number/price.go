// Wrong: reads the sign from the whole part as a number, and -0 has none.

//go:build !original

package breakitfirst

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseCents parses a price like "12.50" into cents.
func ParseCents(s string) (int, error) {
	s = strings.TrimSpace(s)
	whole, frac, dot := strings.Cut(s, ".")
	units, err := strconv.ParseInt(whole, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse price %q: %w", s, err)
	}
	if dot && (len(frac) < 1 || len(frac) > 2) {
		return 0, fmt.Errorf("parse price %q: want one or two digits after the dot", s)
	}
	cents := 0
	for i := range 2 {
		cents *= 10
		if i < len(frac) {
			if frac[i] < '0' || frac[i] > '9' {
				return 0, fmt.Errorf("parse price %q: %q is not a digit", s, frac[i])
			}
			cents += int(frac[i] - '0')
		}
	}
	if units < 0 {
		cents = -cents
	}
	total := int(units)*100 + cents
	return total, nil
}
