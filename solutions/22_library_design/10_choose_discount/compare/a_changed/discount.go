// Package discount prices a cart of one product with a list of discounts.
package discount

import (
	"encoding/json"
	"fmt"
)

// Discount takes cents off a cart.
type Discount interface {
	// Off returns the cents this discount takes off qty units at unit cents.
	Off(unit, qty int) int
}

// wire is how a discount is stored: its kind and its number.
type wire struct {
	Kind string `json:"kind"`
	N    int    `json:"n"`
}

type percent int

// Percent takes p percent off the full price, rounded down.
func Percent(p int) Discount { return percent(p) }

func (p percent) Off(unit, qty int) int { return unit * qty * int(p) / 100 }

func (p percent) MarshalJSON() ([]byte, error) { return json.Marshal(wire{"percent", int(p)}) }

type fixed int

// Fixed takes cents off the full price, but never more than the price.
func Fixed(cents int) Discount { return fixed(cents) }

func (f fixed) Off(unit, qty int) int { return min(int(f), unit*qty) }

func (f fixed) MarshalJSON() ([]byte, error) { return json.Marshal(wire{"fixed", int(f)}) }

type buyGet int

// BuyGet makes every nth unit free: BuyGet(3) is "buy 2, get 1 free".
// An n below 1 takes nothing off.
func BuyGet(n int) Discount { return buyGet(n) }

func (b buyGet) Off(unit, qty int) int {
	if b < 1 {
		return 0
	}
	return qty / int(b) * unit
}

func (b buyGet) MarshalJSON() ([]byte, error) { return json.Marshal(wire{"buyget", int(b)}) }

// Cart is qty units at unit cents each, with discounts.
type Cart struct {
	Unit      int        `json:"unit"`
	Qty       int        `json:"qty"`
	Discounts []Discount `json:"discounts"`
}

// UnmarshalJSON reads a cart written by json.Marshal. A Discount is an
// interface, so each one is rebuilt from its kind.
func (c *Cart) UnmarshalJSON(data []byte) error {
	var w struct {
		Unit      int    `json:"unit"`
		Qty       int    `json:"qty"`
		Discounts []wire `json:"discounts"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	c.Unit, c.Qty, c.Discounts = w.Unit, w.Qty, nil
	for _, d := range w.Discounts {
		switch d.Kind {
		case "percent":
			c.Discounts = append(c.Discounts, Percent(d.N))
		case "fixed":
			c.Discounts = append(c.Discounts, Fixed(d.N))
		case "buyget":
			c.Discounts = append(c.Discounts, BuyGet(d.N))
		default:
			return fmt.Errorf("discount: unknown kind %q", d.Kind)
		}
	}
	return nil
}

// Total is what the customer pays, in cents.
func (c Cart) Total() int {
	total := c.Unit * c.Qty
	for _, d := range c.Discounts {
		total -= d.Off(c.Unit, c.Qty)
	}
	return max(total, 0)
}
