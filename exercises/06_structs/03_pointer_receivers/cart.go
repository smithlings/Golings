// I AM NOT DONE

// A method's receiver is a parameter like any other. A value receiver
// (c Cart) gets a copy, so changes vanish when the method returns. A pointer
// receiver (c *Cart) gets the address and changes the caller's value.
//
//	func (a *Account) Deposit(n int) { a.balance += n } // sticks
//
// You can still call a pointer method on an addressable variable:
// cart.Add(...) means (&cart).Add(...).
//
// Convention: if any method needs a pointer receiver, give all of the
// type's methods pointer receivers, so the method set is consistent.
//
// TODO:
//  1. Run the test: Add runs but the cart stays empty.
//  2. Fix the receivers so Add changes the cart, and keep them consistent.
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
