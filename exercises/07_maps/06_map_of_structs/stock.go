// I AM NOT DONE

// A map value is not addressable: the map may move it at any time. So you
// cannot assign to a field of a struct stored in a map:
//
//	m["pen"].Qty = 3 // compile error: cannot assign to struct field
//
// Read the compile error, then think about what you can do with a value
// that you have copied out of the map.
//
// Done when: the package compiles, Sell lowers the Item's Qty in the map,
// and Sell fails when there is not enough stock or the SKU is unknown.
package stock

import "fmt"

type Item struct {
	Name       string
	Qty        int
	PriceCents int
}

// Sell takes n units of sku out of stock.
func Sell(stock map[string]Item, sku string, n int) error {
	item, ok := stock[sku]
	if !ok {
		return fmt.Errorf("sell %s: unknown SKU", sku)
	}
	if item.Qty < n {
		return fmt.Errorf("sell %s: only %d left", sku, item.Qty)
	}
	stock[sku].Qty -= n
	return nil
}
