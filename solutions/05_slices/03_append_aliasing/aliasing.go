// A slice is a window on a backing array, with a length and a capacity.
// append writes into that array when there is spare capacity, and only
// allocates a new one when there is not.
//
// slices.Clip(s) drops the spare capacity (it is s[:len(s):len(s)], the
// full slice expression), so the next append must copy:
//
//	t := slices.Clip(s) // same elements, cap(t) == len(t)
//
// TODO:
//  1. Fix WithArg so appending never writes into the caller's array.
package aliasing

import "slices"

// WithArg returns base followed by arg.
func WithArg(base []string, arg string) []string {
	return append(slices.Clip(base), arg)
}
