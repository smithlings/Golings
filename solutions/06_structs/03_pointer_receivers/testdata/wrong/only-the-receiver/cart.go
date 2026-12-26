// Wrong, must not compile: Restore still hands over a Cart, and only *Cart has the method.

package cart

type Cart struct {
	Items      []string
	TotalCents int
}

func (c *Cart) Add(item string, cents int) {
	c.Items = append(c.Items, item)
	c.TotalCents += cents
}

func (c *Cart) Count() int {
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
