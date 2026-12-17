// Assigning a struct copies its fields. A slice field is only a small
// header (pointer, length, capacity), so copying the struct copies that
// header, not the elements.
//
// To give a copy its own elements, clone the slice field too:
//
//	b := a
//	b.Tags = slices.Clone(a.Tags)
//
// TODO:
//  1. Make Duplicate give the new invoice its own copy of Lines.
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
