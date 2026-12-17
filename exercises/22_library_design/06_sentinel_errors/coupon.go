// I AM NOT DONE

// An exported error variable is part of the API, as much as a function.
// Callers branch on it with errors.Is, which follows the chain of wrapped
// errors and compares values, not messages. An error that only looks like
// the sentinel, or only quotes its text, does not match. Once you publish
// a sentinel, keep returning it: callers that check for it break silently
// if you stop.
//
// Ask yourself: What breaks silently if you stop returning a sentinel you
// already published?
//
// Done when: Redeem gives each valid code its percent, a caller's errors.Is
// matches every error it returns to ErrUnknown or ErrExpired, and every
// error still names the coupon code.
package coupon

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrUnknown means no coupon has that code.
	ErrUnknown = errors.New("unknown coupon")
	// ErrExpired means the coupon exists but can no longer be used.
	ErrExpired = errors.New("coupon expired")
)

type offer struct {
	percent int
	until   time.Time
}

var offers = map[string]offer{
	"SPRING25": {25, time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)},
	"WINTER10": {10, time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC)},
}

// Redeem returns the discount in percent that code gives at time now.
func Redeem(code string, now time.Time) (int, error) {
	o, ok := offers[code]
	if !ok {
		return 0, errors.New("unknown coupon")
	}
	if now.After(o.until) {
		return 0, fmt.Errorf("redeem %s: %v", code, ErrExpired)
	}
	return o.percent, nil
}
