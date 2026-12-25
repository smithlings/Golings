// Wrong: 150ms doubled each time also gives 600ms for attempt 3.

package durations

import "time"

func ParseTimeout(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

func Backoff(attempt int) time.Duration {
	return 150 * time.Millisecond << (attempt - 1)
}

func Expired(issued, now time.Time, ttl time.Duration) bool {
	return now.Sub(issued) > ttl
}
