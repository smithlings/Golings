// Assigning a struct copies its fields. But a slice field is a small header
// pointing at an array, so the copy points at the same array: the struct
// copy is shallow.
//
//	b := a           // b.Tags and a.Tags share one backing array
//	b.Tags[0] = "x"  // a.Tags[0] is now "x" too
//
// To make the copy independent, clone the slice field too (slices.Clone).
//
// TODO:
//  1. Run the test: editing a line on the duplicate changes the original.
//  2. Make Duplicate give the new invoice its own copy of Lines.
package invoice

import "slices"

type Line struct {
	Item string
	Qty  int
}

type Invoice struct {
	Number string
	Lines  []Line
}

// Duplicate returns a copy of inv under a new number.
func Duplicate(inv Invoice, number string) Invoice {
	inv.Number = number
	inv.Lines = slices.Clone(inv.Lines)
	return inv
}
