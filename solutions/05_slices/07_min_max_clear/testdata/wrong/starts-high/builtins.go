// Wrong: the search starts at 1000, so a museum full of people has 1000 in its quietest room

package builtins

// Clamp limits v to the range [lo, hi].
func Clamp(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

// Quietest gives the lowest of the counters.
func Quietest(counters []int) int {
	lowest := 1000
	for _, n := range counters {
		if n < lowest {
			lowest = n
		}
	}
	return lowest
}

// Reset sets the counters from room on to zero.
func Reset(counters []int, room int) {
	clear(counters[room:])
}
