// append writes into the backing array when there is spare capacity, and
// only allocates when there is not. So two appends to the same slice can
// write to the same memory, and the second silently overwrites the first.
//
//	base := make([]string, 1, 10)
//	a := append(base, "x") // writes base's array at index 1
//	b := append(base, "y") // writes the same index: a[1] is now "y"
//
// slices.Clip(s) drops the spare capacity (it is s[:len(s):len(s)], the
// full slice expression), so the next append must copy.
//
// TODO:
//  1. Run the test: two command lines built from one base clobber each other.
//  2. Fix WithArg so appending never writes into the caller's array.
package aliasing

import "slices"

// WithArg returns base followed by arg.
func WithArg(base []string, arg string) []string {
	return append(slices.Clip(base), arg)
}
