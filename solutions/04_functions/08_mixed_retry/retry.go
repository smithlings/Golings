// Mixed: functions as values, closures, errors as values, and range over
// an int from the loops chapter.
//
// Retry calls op until it succeeds or attempts run out. fmt.Errorf with
// %w wraps an error so callers can still find the original with
// errors.Is:
//
//	return fmt.Errorf("load config: %w", err)
//
// TODO: implement Retry so that
//   - it calls op at most attempts times, stopping at the first nil error
//   - it returns nil when some call succeeded
//   - otherwise it returns "after N attempts: <last error>", wrapping the
//     last error with %w
//   - attempts of 0 or less returns ErrNoAttempts without calling op
//
// Done when: Retry stops at the first success, returns an error matching
// the last error and reading "after N attempts: <last error>" when all
// fail, and returns ErrNoAttempts for attempts < 1 without calling op.
package retry

import (
	"errors"
	"fmt"
)

var ErrNoAttempts = errors.New("retry: attempts must be positive")

func Retry(attempts int, op func() error) error {
	if attempts <= 0 {
		return ErrNoAttempts
	}
	var err error
	for range attempts {
		if err = op(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("after %d attempts: %w", attempts, err)
}
