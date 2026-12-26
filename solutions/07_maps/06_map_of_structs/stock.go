// You cannot take the address of a map value, because the map may move it at any time.
// So you also cannot assign to a field of a struct stored in a map:
//
//	m["pen"].Qty = 3 // compile error: cannot assign to struct field
//
// Read the compile error, then think about what you can do with a value
// that you have copied out of the map.
//
// Sell takes a whole order out of stock. The shop never sends half an order,
// so a line that cannot be sold must not cost the other lines their stock.
// The compiler does not tell you about that part.
//
// Ask yourself: When Sell finds a bad line, what has it changed already?
//
// Done when: Sell lowers the Qty of each Item in the order and changes
// nothing else about it. If a SKU is unknown, a Line asks for less than 1, or
// there is not enough stock, Sell returns an error and the map is as it was.
// An order may have two lines for the same SKU, and then their sum counts.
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
	// This copies the whole stock for each order, which is fine for a small shop.
	// With a million SKUs, add up the order per SKU first, check those sums, and
	// then take them out of stock.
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
		item.Qty -= line.Qty
		left[line.SKU] = item
	}
	maps.Copy(stock, left)
	return nil
}
