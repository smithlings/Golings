// Wrong: two lines for one SKU each fit, and together they do not.

package stock

import (
	"fmt"
)

type Item struct {
	Name       string
	Qty        int
	PriceCents int
}

// Line is one line of an order.
type Line struct {
	SKU string
	Qty int
}

// Sell takes every line of order out of stock, or none of them.
func Sell(stock map[string]Item, order []Line) error {
	for _, line := range order {
		item, ok := stock[line.SKU]
		switch {
		case !ok:
			return fmt.Errorf("sell %s: unknown SKU", line.SKU)
		case line.Qty < 1:
			return fmt.Errorf("sell %s: cannot sell %d", line.SKU, line.Qty)
		case item.Qty < line.Qty:
			return fmt.Errorf("sell %s: only %d left", line.SKU, item.Qty)
		}
	}
	for _, line := range order {
		item := stock[line.SKU]
		item.Qty -= line.Qty
		stock[line.SKU] = item
	}
	return nil
}
