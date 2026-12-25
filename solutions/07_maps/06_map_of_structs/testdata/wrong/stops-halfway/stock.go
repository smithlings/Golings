// Wrong: the lines before the bad one are already gone from the stock.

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
	left := stock
	for _, line := range order {
		item, ok := left[line.SKU]
		if !ok {
			return fmt.Errorf("sell %s: unknown SKU", line.SKU)
		}
		if line.Qty < 1 {
			return fmt.Errorf("sell %s: cannot sell %d", line.SKU, line.Qty)
		}
		if item.Qty < line.Qty {
			return fmt.Errorf("sell %s: only %d left", line.SKU, item.Qty)
		}
		item.Qty -= line.Qty
		left[line.SKU] = item
	}
	return nil
}
