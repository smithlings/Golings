// I AM NOT DONE

// Total prices a checkout: bulk, loyalty and coupon discounts add up, and
// the customer pays what is left. Ten items are meant to count as a bulk
// order, and they do not get the discount yet.
//
// Done when: Total gives an Order the bulk discount from the tenth item, and
// every other total stays the same.
package discount

// Order is one checkout. UnitCents is the price of one item.
type Order struct {
	UnitCents int
	Qty       int
	Loyal     bool
	Coupon    string
}

// rule is one way an order earns a discount.
type rule interface {
	// discount returns the cents taken off a subtotal.
	discount(o Order, subtotal int) int
}

type bulk struct{}

func (bulk) discount(o Order, subtotal int) int {
	if o.Qty > 10 {
		return subtotal / 10
	}
	return 0
}

type loyalty struct{}

func (loyalty) discount(o Order, subtotal int) int {
	if o.Loyal {
		return subtotal * 5 / 100
	}
	return 0
}

type coupon struct{}

func (coupon) discount(o Order, subtotal int) int {
	if o.Coupon == "WELCOME5" {
		return 500
	}
	return 0
}

var rules = []rule{bulk{}, loyalty{}, coupon{}}

// Total is what the customer pays, in cents. Discounts add up, and the
// total never goes below zero.
func Total(o Order) int {
	subtotal := o.UnitCents * o.Qty
	off := 0
	for _, r := range rules {
		off += r.discount(o, subtotal)
	}
	return max(subtotal-off, 0)
}
