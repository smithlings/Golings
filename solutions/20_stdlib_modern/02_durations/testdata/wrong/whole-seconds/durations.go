// Wrong: drops the fraction of a second, so a token lives up to 1s too long.

package durations

import "time"

func ParseTimeout(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

func Backoff(attempt int) time.Duration {
	return time.Duration(attempt) * 200 * time.Millisecond
}

func Expired(issued, now time.Time, ttl time.Duration) bool {
	return now.Unix()-issued.Unix() > int64(ttl/time.Second)
}
