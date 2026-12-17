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
	// competes reports whether the rule is one of those where only the
	// largest applies, instead of adding to the rest.
	competes() bool
}

type bulk struct{}

func (bulk) competes() bool { return true }

func (bulk) discount(o Order, subtotal int) int {
	if o.Qty >= 10 {
		return subtotal / 10
	}
	return 0
}

type loyalty struct{}

func (loyalty) competes() bool { return false }

func (loyalty) discount(o Order, subtotal int) int {
	if o.Loyal {
		return subtotal * 5 / 100
	}
	return 0
}

type coupon struct{}

func (coupon) competes() bool { return true }

func (coupon) discount(o Order, subtotal int) int {
	if o.Coupon == "WELCOME5" {
		return 500
	}
	return 0
}

var rules = []rule{bulk{}, loyalty{}, coupon{}}

// Total is what the customer pays, in cents. Of the competing discounts
// only the largest applies, the others add up, and together they never
// exceed 30% of the subtotal.
func Total(o Order) int {
	subtotal := o.UnitCents * o.Qty
	off, best := 0, 0
	for _, r := range rules {
		d := r.discount(o, subtotal)
		if r.competes() {
			best = max(best, d)
		} else {
			off += d
		}
	}
	off = min(off+best, subtotal*30/100)
	return subtotal - off
}
