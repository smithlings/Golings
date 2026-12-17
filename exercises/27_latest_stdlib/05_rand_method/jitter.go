// I AM NOT DONE

// Go 1.27 allows methods with their own type parameters (see
// 07_generic_methods), and math/rand/v2 uses them to give *rand.Rand an N
// method that matches the top-level rand.N.
//
//	r := rand.New(rand.NewPCG(1, 2)) // seeded: same numbers every run
//	die := r.N(6) + 1                // an int from 1 to 6
//
// The argument can be any integer type, including time.Duration, and the
// result has that type.
//
// Before 1.27 only the top-level rand.N was generic, and code with its own
// *Rand wrote time.Duration(r.Int64N(int64(max))). When a function takes a
// *rand.Rand as a parameter, a test can pass in a seeded one. The top-level
// functions cannot be seeded.
//
// Done when: Backoff returns a duration in [base, 1.5*base), and two
// *rand.Rand values seeded the same give the same Backoff sequence.
package jitter

import (
	"math/rand/v2"
	"time"
)

// Backoff returns base plus a random jitter in [0, spread), drawn from r.
func Backoff(r *rand.Rand, base, spread time.Duration) time.Duration {
	return base + rand.N(spread)
}
