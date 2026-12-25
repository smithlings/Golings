// Wrong: the new Item has only a quantity.

package stock

import (
	"fmt"
	"maps"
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
	left := maps.Clone(stock)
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
		left[line.SKU] = Item{Qty: item.Qty - line.Qty}
	}
	maps.Copy(stock, left)
	return nil
}
