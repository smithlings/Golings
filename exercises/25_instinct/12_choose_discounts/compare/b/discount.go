package discount

// Order is one checkout. UnitCents is the price of one item.
type Order struct {
	UnitCents int
	Qty       int
	Loyal     bool
	Coupon    string
}

// Total is what the customer pays, in cents. Discounts add up, and the
// total never goes below zero.
func Total(o Order) int {
	subtotal := o.UnitCents * o.Qty
	off := 0
	if o.Qty >= 10 {
		off += subtotal / 10
	}
	if o.Loyal {
		off += subtotal * 5 / 100
	}
	if o.Coupon == "WELCOME5" {
		off += 500
	}
	return max(subtotal-off, 0)
}
