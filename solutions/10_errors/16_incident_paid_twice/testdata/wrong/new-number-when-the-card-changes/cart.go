// Wrong: another card gets a new number, though the first one may have paid without an answer.

package paidtwice

// Cart holds the seats that one customer wants to buy. The page makes a new one for each
// purchase and keeps it until the seats are paid.
type Cart struct {
	Card  string // the last four digits
	seats []string
	cents int

	numberCard string
	number     int // of the payment, the same for each try, or 0 before the first
}

// Add puts a seat into the cart.
func (c *Cart) Add(seat string, cents int) {
	c.seats = append(c.seats, seat)
	c.cents += cents
}
