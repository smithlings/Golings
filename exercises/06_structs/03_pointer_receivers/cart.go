// I AM NOT DONE

// A method's receiver is a parameter like any other. A value receiver
// gets a copy, so changes vanish when the method returns. A pointer
// receiver gets the address and changes the caller's value.
//
//	func (s *Stack) Push(n int) { s.items = append(s.items, n) }
//
// You can still call a pointer method on an addressable variable:
// stack.Push(1) means (&stack).Push(1).
//
// Convention: if any method needs a pointer receiver, give all of the
// type's methods pointer receivers, so the method set is consistent.
//
// Done when: on a Cart, after Add("coffee", 450) and Add("bagel", 300), Count is 2
// and TotalCents is 750.
package cart

type Cart struct {
	Items      []string
	TotalCents int
}

func (c Cart) Add(item string, cents int) {
	c.Items = append(c.Items, item)
	c.TotalCents += cents
}

func (c Cart) Count() int {
	return len(c.Items)
}
