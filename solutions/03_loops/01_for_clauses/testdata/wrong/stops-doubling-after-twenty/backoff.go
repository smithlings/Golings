// Wrong: stops doubling after 20 steps, so a base of 1ms never gets to a day.

package backoff

import "time"

func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i := range attempts {
		delays = append(delays, min(base<<min(i, 20), limit))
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
