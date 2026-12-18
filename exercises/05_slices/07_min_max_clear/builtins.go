// I AM NOT DONE

// Go 1.21 added three built-ins: min and max over any ordered values, and
// clear, which zeroes every element of a slice (or empties a map).
//
//	lowest := min(a, b, c)
//	clear(seen) // seen is a map: now empty
//
// On a slice, clear sets every element to its zero value and leaves the
// length alone. For a whole slice, slices.Min and slices.Max find the
// extremes.
//
// Assigning nil to a slice parameter changes only the function's local
// copy of the slice header. The caller's elements stay as they were.
//
// TODO:
//  1. Clamp has a bug. Rewrite it as one line with the new built-ins.
//  2. Make Reset zero the caller's counters.
//
// Done when: Clamp(v, 0, 100) gives 0 for -5, 50 for 50 and 100 for 250,
// and is written with the min and max built-ins, and Reset leaves the caller's slice as all zeros, same length.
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

// Reset sets every counter to zero.
func Reset(counters []int) {
	counters = nil
}
