package invoice

import (
	"errors"
	"fmt"
	"strings"
)

// ErrUnknownCode is returned for a discount code the shop does not have.
var ErrUnknownCode = errors.New("unknown discount code")

// discounts maps each code to the percent it takes off. Codes are stored in
// upper case; customers type them in any case.
var discounts = map[string]int{
	"WELCOME10": 10,
	"STAFF25":   25,
	"SPRING5":   5,
}

// discountFor returns the percent off for code. An empty code means no
// discount.
func discountFor(code string) (int, error) {
	if code == "" {
		return 0, nil
	}
	pct, ok := discounts[strings.ToUpper(code)]
	if !ok {
		return 0, fmt.Errorf("%q: %w", code, ErrUnknownCode)
	}
	return pct, nil
}
