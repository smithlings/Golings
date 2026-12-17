// time.Duration is an int64 count of nanoseconds with a unit attached.
// Make one by multiplying a unit constant, and let time.ParseDuration read
// config text like "1m30s" or "250ms":
//
//	timeout := 3 * time.Second
//	d, err := time.ParseDuration("1h15m")
//	wait := time.Duration(n) * time.Millisecond // n is an int
//	age := now.Sub(start)                       // a time.Duration
//
// TODO:
//  1. Make ParseTimeout accept duration strings like "1m30s" and "250ms",
//     and reject a bare number with no unit.
//  2. Fix Backoff: attempt n waits n * 200 milliseconds.
//  3. Make Expired report whether more than ttl has passed since issued.
package durations

import "time"

func ParseTimeout(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

func Backoff(attempt int) time.Duration {
	return time.Duration(attempt) * 200 * time.Millisecond
}

func Expired(issued, now time.Time, ttl time.Duration) bool {
	return now.Sub(issued) > ttl
}
