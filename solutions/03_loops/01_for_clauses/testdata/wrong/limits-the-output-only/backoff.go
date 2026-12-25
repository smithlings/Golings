// Wrong: d itself still doubles, until it overflows.

package backoff

import "time"

// Backoff returns the delays before a number of attempts.
func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i, d := 0, base; i < attempts; i, d = i+1, d*2 {
		delays = append(delays, min(d, limit))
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
