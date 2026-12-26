// Package discount prices a cart of one product with a list of discounts.
package discount

import (
	"encoding/json"
	"fmt"
)

// Discount takes cents off a cart.
type Discount struct {
	Kind string `json:"kind"`
	N    int    `json:"n"`
}

// UnmarshalJSON reads a stored discount and rejects a kind it does not know.
func (d *Discount) UnmarshalJSON(data []byte) error {
	type plain Discount // without the method, so no endless loop
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	switch p.Kind {
	case "percent", "fixed", "buyget":
		*d = Discount(p)
		return nil
	}
	return fmt.Errorf("discount: unknown kind %q", p.Kind)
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
	switch d.Kind {
	case "percent":
		return full * d.N / 100
	case "fixed":
		return min(d.N, full)
	case "buyget":
		if d.N < 1 {
			return 0
		}
		return qty / d.N * unit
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
	return max(total, 0)
}
