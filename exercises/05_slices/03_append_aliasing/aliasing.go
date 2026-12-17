// I AM NOT DONE

// A slice is a window on a backing array, with a length and a capacity.
// append writes into that array when there is spare capacity, and only
// allocates a new one when there is not.
//
// Two appends to the same slice can therefore write the same slot:
//
//	a := make([]int, 2, 4)
//	b := append(a, 1)
//	c := append(a, 2) // b[2] is now 2 as well: b and c share an array
//
// The slices package has helpers that copy or trim a slice.
//
// TODO:
//  1. Fix WithArg so appending never writes into the caller's array.
//
// Done when: two WithArg calls on the same base slice return two
// independent commands, each ending in its own arg.
package aliasing

// WithArg returns base followed by arg.
func WithArg(base []string, arg string) []string {
	return append(base, arg)
}
