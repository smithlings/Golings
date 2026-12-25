// Wrong: halves a number below 0 too.

package backoff

import "time"

func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	delays := make([]time.Duration, 0, attempts)
	for d := min(base, limit); len(delays) < attempts; d = min(d*2, limit) {
		delays = append(delays, d)
	}
	return delays
}

func Halvings(n int) int {
	count := 0
	for ; n != 1 && n != 0; n /= 2 {
		count++
	}
	return count
}
