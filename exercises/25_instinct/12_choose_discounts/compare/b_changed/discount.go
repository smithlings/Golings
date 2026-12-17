package discount

// Order is one checkout. UnitCents is the price of one item.
type Order struct {
	UnitCents int
	Qty       int
	Loyal     bool
	Coupon    string
}

// Total is what the customer pays, in cents. Bulk and coupon do not add
// up: the larger of the two applies. Loyalty adds to it, and together they
// never exceed 30% of the subtotal.
func Total(o Order) int {
	subtotal := o.UnitCents * o.Qty
	bulk, loyal, coupon := 0, 0, 0
	if o.Qty >= 10 {
		bulk = subtotal / 10
	}
	if o.Loyal {
		loyal = subtotal * 5 / 100
	}
	if o.Coupon == "WELCOME5" {
		coupon = 500
	}
	off := min(max(bulk, coupon)+loyal, subtotal*30/100)
	return subtotal - off
}
