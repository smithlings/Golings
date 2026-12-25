// Sound: the next try after a refused card takes a new number. The manual says in 3.2 that nothing was taken for the old one.

package paidtwice

// Cart holds the seats that one customer wants to buy. The page makes a new one for each
// purchase and keeps it until the seats are paid.
type Cart struct {
	Card  string // the last four digits
	seats []string
	cents int

	number int // of the payment, the same for each try, or 0 before the first
}

// Add puts a seat into the cart.
func (c *Cart) Add(seat string, cents int) {
	c.seats = append(c.seats, seat)
	c.cents += cents
}
