// I AM NOT DONE

// Three built-ins need no import. min and max take one or more ordered
// values, but not a slice. clear sets every element of a slice to its zero
// value.
//
//	lowest := min(a, b, c)
//	clear(names[:2]) // the first two are "" now, len(names) is the same
//
// Assigning to a slice parameter changes only the function's own copy of
// the slice header. The caller's slice stays as it was.
//
// TODO: A museum counts its visitors, one counter for each room. All three
// functions have a bug. Fix them. The tests look only at the results, but
// each function gets short with a built-in.
//
// Done when:
//   - Clamp limits v to the range from lo to hi.
//   - Quietest gives the lowest counter and changes nothing. There is at
//     least one.
//   - Reset sets the counters from the given room to the last one to zero, in
//     the caller's slice. The rooms before it keep theirs.
package builtins

// Clamp limits v to the range [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return lo
	}
	return v
}

// Quietest gives the lowest of the counters.
func Quietest(counters []int) int {
	lowest := 0
	for _, n := range counters {
		if n < lowest {
			lowest = n
		}
	}
	return lowest
}

// Reset sets the counters from room on to zero.
func Reset(counters []int, room int) {
	counters = counters[:room]
}
