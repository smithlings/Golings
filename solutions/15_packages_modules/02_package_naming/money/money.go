// Package money formats and parses amounts in euro cents.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Format renders cents as "€12.30".
func Format(cents int) string {
	return fmt.Sprintf("€%d.%02d", cents/100, cents%100)
}

// Parse reads "12.30" or "€12.30" into cents. It needs both cent digits.
func Parse(s string) (int, error) {
	euros, cents, ok := strings.Cut(strings.TrimPrefix(s, "€"), ".")
	if !ok || len(cents) != 2 {
		return 0, fmt.Errorf("parse %q: want euros.cents", s)
	}
	e, err := strconv.Atoi(euros)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", s, err)
	}
	c, err := strconv.Atoi(cents)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", s, err)
	}
	return e*100 + c, nil
}
