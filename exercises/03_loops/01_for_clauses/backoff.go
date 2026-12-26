// I AM NOT DONE

// for is Go's only loop keyword. It has three shapes:
//
//	for i := 10; i > 0; i -= 3 { ... } // init; condition; post
//	for queue.Len() > 0 { ... }        // condition only: a while loop
//	for { ... }                         // forever, until break or return
//
// A time.Duration is an int64 that counts nanoseconds.
//
// The init and post parts may set several variables at once:
//
//	for a, b := 0, 1; a < 100; a, b = b, a+b { ... } // Fibonacci numbers
//
// TODO:
//  1. Backoff returns the delay before each retry attempt. A program that gets no
//     answer waits that long before it asks again. The first delay is base, and
//     each one after is double the previous, but never more than limit. A server was
//     down for a night, and in the morning it was flooded with requests. Fill in
//     PREDICT.md first, then find out why.
//  2. Halvings counts how many times n can be halved (integer division)
//     before it reaches 1 or less.
//
// Done when:
//
//   - Backoff(100ms, 1s, 5) is 100ms 200ms 400ms 800ms 1s.
//   - No delay is above limit, not even the first, however many attempts there
//     are. limit is a day at most.
//   - With 0 attempts, Backoff is empty.
//   - Halvings(8) is 3, Halvings(9) is 3, and Halvings(1) is 0, as is every number below 1.
package backoff

import "time"

// Backoff returns the delays before a number of attempts.
func Backoff(base, limit time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i, d := 0, base; i < attempts; i, d = i+1, d*2 {
		delays = append(delays, min(d, limit))
	}
	return delays
}

// Halvings returns how often n can be halved before it is 1 or less.
func Halvings(n int) int {
	count := 0
	for n > 0 {
		n /= 2
		count++
	}
	return count
}
