// Wrong: a number that is negative is replaced, and one that has become 0 is not.

package backoff

import "time"

// Backoff returns the delays before a number of attempts.
func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i, d := 0, base; i < attempts; i, d = i+1, d*2 {
		if d < 0 {
			delays = append(delays, limit)
			continue
		}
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
