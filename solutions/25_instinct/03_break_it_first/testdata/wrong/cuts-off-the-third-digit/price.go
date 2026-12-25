// Wrong: 1.999 becomes 199 cents instead of an error.

//go:build !original

package breakitfirst

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseCents parses a price like "12.50" into cents.
func ParseCents(s string) (int, error) {
	number, minus := strings.CutPrefix(strings.TrimSpace(s), "-")
	whole, frac, dot := strings.Cut(number, ".")
	if !digits(whole) || dot && !digits(frac) {
		return 0, fmt.Errorf("parse price %q: want digits, and at most two after a dot", s)
	}
	frac = (frac + "00")[:2]
	sign := ""
	if minus {
		sign = "-"
	}
	cents, err := strconv.Atoi(sign + whole + frac)
	if err != nil {
		return 0, fmt.Errorf("parse price %q: %w", s, err)
	}
	return cents, nil
}

// digits reports whether s is one or more ASCII digits.
func digits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}
