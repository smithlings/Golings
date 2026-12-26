// Sound: doubles only while the delay is at most half the limit, so no number is ever above it.

package backoff

import "time"

func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	d := base
	for range attempts {
		if d > limit {
			d = limit
		}
		delays = append(delays, d)
		if d > limit/2 {
			d = limit
		} else {
			d *= 2
		}
	}
	return delays
}

func Halvings(n int) int {
	count := 0
	for ; n > 1; n /= 2 {
		count++
	}
	return count
}
