// I AM NOT DONE

// A cart holds some units of one product and a list of discounts. Each
// discount knows how many cents it takes off the full price. Callers build
// discounts with Percent, Fixed and BuyGet and never look inside them.
//
// Two discounts together can take off more than the cart is worth. The
// customer must never be paid to check out.
//
// Ask yourself: Where is the one place that sees every discount at once?
//
// Done when: Cart.Total never returns less than 0, however many Discount
// values from Percent, Fixed and BuyGet a cart holds, and every other total
// stays as it is.
package discount

// Discount takes cents off a cart.
type Discount struct {
	kind string
	n    int
}

// Percent takes p percent off the full price, rounded down.
func Percent(p int) Discount { return Discount{"percent", p} }

// Fixed takes cents off the full price, but never more than the price.
func Fixed(cents int) Discount { return Discount{"fixed", cents} }

// BuyGet makes every nth unit free: BuyGet(3) is "buy 2, get 1 free".
// An n below 1 takes nothing off.
func BuyGet(n int) Discount { return Discount{"buyget", n} }

// Off returns the cents this discount takes off qty units at unit cents.
func (d Discount) Off(unit, qty int) int {
	full := unit * qty
	switch d.kind {
	case "percent":
		return full * d.n / 100
	case "fixed":
		return min(d.n, full)
	case "buyget":
		if d.n < 1 {
			return 0
		}
		return qty / d.n * unit
	}
	return 0
}

// Cart is qty units at unit cents each, with discounts.
type Cart struct {
	Unit      int        `json:"unit"`
	Qty       int        `json:"qty"`
	Discounts []Discount `json:"discounts"`
}

// Total is what the customer pays, in cents.
func (c Cart) Total() int {
	total := c.Unit * c.Qty
	for _, d := range c.Discounts {
		total -= d.Off(c.Unit, c.Qty)
	}
	return total
}
