// I AM NOT DONE

// Go 1.21 added three built-ins: min and max over any ordered values, and
// clear, which zeroes every element of a slice (or empties a map).
//
//	lowest := min(a, b, c)
//	clear(buf) // every element is now its zero value; len is unchanged
//
// For a whole slice, slices.Min and slices.Max do the same job.
//
// Assigning nil to a slice parameter changes only the function's local
// copy of the slice header. The caller's elements stay as they were.
//
// TODO:
//  1. Rewrite Clamp as one line with min and max.
//  2. Make Reset zero the caller's counters with clear.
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
