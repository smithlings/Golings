// Wrong: 30 doublings of an hour do not fit in a Duration.

package backoff

import "time"

// Backoff returns the delays before a number of attempts.
func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i := range attempts {
		delays = append(delays, min(base<<min(i, 30), limit))
	}
	return delays
}

// Halvings returns how often n can be halved before it is 1 or less.
func Halvings(n int) int {
	count := 0
	for n > 1 {
		n /= 2
		count++
	}
	return count
}
