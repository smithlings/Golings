// Wrong: every delay from the eleventh on is the limit, also with a small base.

package backoff

import "time"

func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i := range attempts {
		d := limit
		if i < 10 {
			d = min(base<<i, limit)
		}
		delays = append(delays, d)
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
