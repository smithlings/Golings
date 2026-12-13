// I AM NOT DONE

// A map value is not addressable: the map may move it at any time. So you
// cannot assign to a field of a struct stored in a map:
//
//	m["pen"].Qty = 3 // compile error: cannot assign to struct field
//
// There are two fixes. Read the value, change the copy, and write it back:
//
//	item := m["pen"]
//	item.Qty = 3
//	m["pen"] = item
//
// Or store pointers (map[string]*Item), at the cost of nil checks and
// shared mutation. Prefer the copy-and-store-back form for small structs.
//
// TODO:
//  1. Read the compile error.
//  2. Fix Sell with read-modify-write.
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
