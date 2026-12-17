//go:build mutant2

package untestedbranch

import "errors"

// ErrNoRegion is returned for an empty region code.
var ErrNoRegion = errors.New("no region")

// Mutant: an order of exactly the threshold pays the fee.
func Fee(region string, orderCents int) (int, error) {
	if region == "" {
		return 0, ErrNoRegion
	}
	base, free := 499, 5000
	if remote(region) {
		base, free = 998, 15000
	}
	if orderCents > free {
		return 0, nil
	}
	return base, nil
}

func remote(region string) bool {
	switch region {
	case "AK", "HI", "PR":
		return true
	}
	return false
}
