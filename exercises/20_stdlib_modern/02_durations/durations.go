// I AM NOT DONE

// time.Duration is an int64 count of nanoseconds with a unit attached.
// Make one by multiplying a unit constant, as in 3 * time.Second. Config
// text like "1m30s" or "250ms" is read by a parser in the time package.
//
// Ask yourself: What does a bare number mean, and why is that a bug for a
// timeout?
//
// Done when: ParseTimeout accepts "1m30s" and "250ms" and rejects a bare
// number other than 0, such as "30". Backoff waits 200 milliseconds per
// attempt, so Backoff(3) is 600 milliseconds. Expired is true only when more
// than ttl has passed since issued, by however little.
package durations

import (
	"strconv"
	"time"
)

func ParseTimeout(s string) (time.Duration, error) {
	seconds, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return time.Duration(seconds), nil
}

func Backoff(attempt int) time.Duration {
	return time.Duration(attempt * 200)
}

func Expired(issued, now time.Time, ttl time.Duration) bool {
	return now.Unix()-issued.Unix() > int64(ttl)
}
