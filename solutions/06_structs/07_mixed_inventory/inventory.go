// Mixed: structs, pointer receivers, slices and errors.
//
// An Inventory holds items in a slice, at most one Item per SKU, which
// is the code of a product.
//
//	Add(sku, qty)    an error unless qty > 0. An existing SKU grows by
//	                 qty, and a new SKU is appended.
//	Remove(sku, qty) an error unless qty > 0, and an error if the SKU is
//	                 missing or has fewer than qty. An item that reaches
//	                 0 is deleted from the slice.
//	Items()          a copy of the items sorted by SKU, so callers cannot
//	                 change the inventory through it.
//
// The zero Inventory must be ready to use.
//
// TODO: implement the three methods.
//
// Done when:
//
//   - Items on an Inventory returns a sorted list of Item values, without
//     items at 0. The list is a copy.
//   - Add and Remove return an error for a quantity that is not positive.
//   - Remove returns an error for a missing SKU, or one with too little stock.
//   - A call that returns an error changes nothing.
package inventory

import (
	"cmp"
	"fmt"
	"slices"
)

type Item struct {
	SKU string
	Qty int
}

type Inventory struct {
	items []Item
}

func (inv *Inventory) Add(sku string, qty int) error {
	if qty <= 0 {
		return fmt.Errorf("add %s: quantity %d must be positive", sku, qty)
	}
	if i := inv.index(sku); i >= 0 {
		inv.items[i].Qty += qty
		return nil
	}
	inv.items = append(inv.items, Item{SKU: sku, Qty: qty})
	return nil
}

func (inv *Inventory) Remove(sku string, qty int) error {
	if qty <= 0 {
		return fmt.Errorf("remove %s: quantity %d, want more than 0", sku, qty)
	}
	i := inv.index(sku)
	if i < 0 {
		return fmt.Errorf("remove %s: not in inventory", sku)
	}
	if inv.items[i].Qty < qty {
		return fmt.Errorf("remove %s: have %d, want %d", sku, inv.items[i].Qty, qty)
	}
	inv.items[i].Qty -= qty
	if inv.items[i].Qty == 0 {
		inv.items = slices.Delete(inv.items, i, i+1)
	}
	return nil
}

func (inv *Inventory) Items() []Item {
	items := slices.Clone(inv.items)
	slices.SortFunc(items, func(a, b Item) int { return cmp.Compare(a.SKU, b.SKU) })
	return items
}

func (inv *Inventory) index(sku string) int {
	return slices.IndexFunc(inv.items, func(it Item) bool { return it.SKU == sku })
}
