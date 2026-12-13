// I AM NOT DONE

// time.Duration is an int64 count of nanoseconds with a unit attached.
// Multiply a unit constant to make one, and let time.ParseDuration read
// config text like "1m30s" or "250ms":
//
//	timeout := 3 * time.Second
//	d, err := time.ParseDuration("1h15m")
//	deadline := time.Now().Add(timeout)
//
// A bare number is nanoseconds. time.Sleep(100) sleeps 100ns, and
// time.Duration(n) for an int n is n nanoseconds. Convert the count, then
// multiply by the unit: time.Duration(n) * time.Millisecond. Keep values as
// time.Duration all the way through instead of passing seconds as an int.
//
// TODO:
//  1. Make ParseTimeout accept duration strings like "1m30s" and "250ms",
//     and reject a bare number with no unit.
//  2. Fix Backoff: attempt n waits n * 200 milliseconds.
//  3. Make Expired report whether more than ttl has passed since issued.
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
