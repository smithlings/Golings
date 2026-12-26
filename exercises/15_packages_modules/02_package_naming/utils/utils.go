// Package utils has helpers.
package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// FormatMoney renders cents as "€12.30".
func FormatMoney(cents int) string {
	return fmt.Sprintf("€%d.%02d", cents/100, cents%100)
}

// ParseMoney reads "12.30" or "€12.30" into cents. It needs both cent digits.
func ParseMoney(s string) (int, error) {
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
