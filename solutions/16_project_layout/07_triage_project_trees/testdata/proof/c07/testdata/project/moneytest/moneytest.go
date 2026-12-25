// Package moneytest has helpers for our own tests.
package moneytest

import "math/rand/v2"

// Amounts returns n random amounts in cents.
func Amounts(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = rand.IntN(1_000_000)
	}
	return out
}
