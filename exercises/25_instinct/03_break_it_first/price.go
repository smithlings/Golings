//go:build !original

package breakitfirst

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseCents parses a price like "12.50" into cents.
func ParseCents(s string) (int, error) {
	whole, frac, _ := strings.Cut(strings.TrimSpace(s), ".")
	units, err := strconv.Atoi(whole)
	if err != nil {
		return 0, fmt.Errorf("parse price %q: %w", s, err)
	}
	cents := 0
	if frac != "" {
		cents, err = strconv.Atoi(frac)
		if err != nil {
			return 0, fmt.Errorf("parse price %q: %w", s, err)
		}
	}
	return units*100 + cents, nil
}
