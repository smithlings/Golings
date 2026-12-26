//go:build !mutant1 && !mutant2 && !mutant3

package untestedbranch

import "errors"

// ErrNoRegion is returned for an empty region code.
var ErrNoRegion = errors.New("no region")

// Fee returns the shipping fee in cents for an order. Orders of 5000 cents
// or more ship free, except to remote regions, where the free threshold is
// 15000 and the base fee doubles.
func Fee(region string, orderCents int) (int, error) {
	if region == "" {
		return 0, ErrNoRegion
	}
	base, free := 499, 5000
	if remote(region) {
		base, free = 998, 15000
	}
	if orderCents >= free {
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
