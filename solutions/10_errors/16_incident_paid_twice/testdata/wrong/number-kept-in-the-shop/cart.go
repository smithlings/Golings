// Wrong: the shop keeps the number until something is paid, so the next customer gets it.

package paidtwice

// Cart holds the seats that one customer wants to buy. The page makes a new one for each
// purchase and keeps it until the seats are paid.
type Cart struct {
	Card  string // the last four digits
	seats []string
	cents int
}

// Add puts a seat into the cart.
func (c *Cart) Add(seat string, cents int) {
	c.seats = append(c.seats, seat)
	c.cents += cents
}
