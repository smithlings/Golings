// I AM NOT DONE

// A method is a function that belongs to a type. func (c Cart) Count() int is called as
// cart.Count(), and the c in front of its name is the receiver.
//
// The receiver is a parameter like any other. A value receiver
// gets a copy, so changes vanish when the method returns. A pointer
// receiver gets the address and changes the caller's value.
//
//	func (s *Stack) Push(n int) { s.items = append(s.items, n) }
//
// You can still call a pointer method on a variable:
// stack.Push(1) means (&stack).Push(1).
//
// An interface is a list of methods, and a variable of that type can hold any
// value that has them. Adder below is one. (Chapter 09 is all about them.) An
// interface value holds a copy of what you put into it. If Add has a pointer
// receiver, only a *Cart has Add in its method set, so you must put &c into the
// interface.
//
// Convention: if any method needs a pointer receiver, give all of the
// type's methods pointer receivers, so the method set is consistent.
//
// The shipped code compiles, and every cart stays empty. When you have fixed
// Add, the compiler finds a second place that was wrong all the time.
//
// Done when:
//
//   - On a Cart, after Add("coffee", 450) and Add("bagel", 300), Count is 2 and
//     TotalCents is 750.
//   - Restore returns a cart with every Line in it, in order.
//   - AddAll still works with any Adder, not only with a cart.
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

// Line is one line of a saved cart.
type Line struct {
	Item  string
	Cents int
}

// Adder is anything that takes items: a cart, an order, a wish list.
type Adder interface {
	Add(item string, cents int)
}

// AddAll adds every line to a.
func AddAll(a Adder, lines []Line) {
	for _, line := range lines {
		a.Add(line.Item, line.Cents)
	}
}

// Restore builds a cart from the lines that were saved.
func Restore(lines []Line) Cart {
	var c Cart
	AddAll(c, lines)
	return c
}
