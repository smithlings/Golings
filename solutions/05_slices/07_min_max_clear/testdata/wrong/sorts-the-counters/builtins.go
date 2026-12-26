// Wrong: the lowest counter is right, but the rooms have changed places in the caller's slice

package builtins

import "slices"

// Clamp limits v to the range [lo, hi].
func Clamp(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

// Quietest gives the lowest of the counters.
func Quietest(counters []int) int {
	slices.Sort(counters)
	return counters[0]
}

// Reset sets the counters from room on to zero.
func Reset(counters []int, room int) {
	clear(counters[room:])
}
