// for is Go's only loop keyword. It has three shapes:
//
//	for i := 10; i > 0; i -= 3 { ... } // init; condition; post
//	for queue.Len() > 0 { ... }        // condition only: a while loop
//	for { ... }                         // forever, until break or return
//
// The init and post parts may set several variables at once:
//
//	for a, b := 0, 1; a < 100; a, b = b, a+b { ... } // Fibonacci numbers
//
// TODO:
//  1. Backoff returns the delay before each retry attempt. The first is
//     base, and each one after is double the previous.
//  2. Halvings counts how many times n can be halved (integer division)
//     before it reaches 1 or less.
//
// Pick the shape of for that fits each one.
//
// Done when: Backoff(100ms, 4) is 100ms 200ms 400ms 800ms, Backoff(1s, 0)
// is empty, and Halvings(8) is 3, Halvings(9) is 3, Halvings(1) is 0.
package backoff

import "time"

func Backoff(base time.Duration, attempts int) []time.Duration {
	var delays []time.Duration
	for i, d := 0, base; i < attempts; i, d = i+1, d*2 {
		delays = append(delays, d)
	}
	return delays
}

func Halvings(n int) int {
	count := 0
	for n > 1 {
		n /= 2
		count++
	}
	return count
}
