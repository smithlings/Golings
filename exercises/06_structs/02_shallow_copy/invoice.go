// I AM NOT DONE

// Assigning a struct copies its fields. A slice field is only a small
// header (pointer, length, capacity), so copying the struct copies that
// header, not the elements.
//
// The two structs are separate, but their slice fields share one backing
// array: writing an element through one shows up in the other.
//
// TODO:
//  1. Make Duplicate give the new invoice its own copy of Lines.
//
// Done when: Duplicate returns the Invoice under the new number, and
// editing a Line in the duplicate leaves the original unchanged.
package invoice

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
	return inv
}
