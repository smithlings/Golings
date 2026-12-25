// Sound: a loop over the attempts and a delay outside of it, and Halvings with three clauses and no body variable.

package backoff

import "time"

// Backoff returns the delays before a number of attempts.
func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	delay := min(base, limit)
	for range attempts {
		delays = append(delays, delay)
		delay = min(delay*2, limit)
	}
	return delays
}

// Halvings returns how often n can be halved before it is 1 or less.
func Halvings(n int) int {
	count := 0
	for ; n > 1; n /= 2 {
		count++
	}
	return count
}
