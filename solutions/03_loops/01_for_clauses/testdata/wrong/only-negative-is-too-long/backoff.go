// Wrong: takes only a delay of 0 or less for an overflow, and one that has wrapped around can be above 0.

package backoff

import "time"

func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i, d := 0, base; i < attempts; i, d = i+1, d*2 {
		if d <= 0 || d > limit {
			delays = append(delays, limit)
		} else {
			delays = append(delays, d)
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
