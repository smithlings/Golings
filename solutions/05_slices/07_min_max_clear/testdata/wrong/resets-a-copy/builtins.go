// Wrong: the zeros go into a clone that the caller never sees

package builtins

import "slices"

// Clamp limits v to the range [lo, hi].
func Clamp(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

// Quietest gives the lowest of the counters.
func Quietest(counters []int) int {
	lowest := counters[0]
	for _, n := range counters {
		lowest = min(lowest, n)
	}
	return lowest
}

// Reset sets the counters from room on to zero.
func Reset(counters []int, room int) {
	counters = slices.Clone(counters)
	clear(counters[room:])
}
