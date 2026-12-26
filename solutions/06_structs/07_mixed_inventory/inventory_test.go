package inventory

import (
	"slices"
	"testing"
)

func TestInventory(t *testing.T) {
	var inv Inventory
	for _, step := range []struct {
		sku string
		qty int
	}{{"pen", 10}, {"ink", 2}, {"pen", 5}, {"cap", 1}} {
		if err := inv.Add(step.sku, step.qty); err != nil {
			t.Fatalf("Add(%q, %d) = %v", step.sku, step.qty, err)
		}
	}
	if err := inv.Remove("ink", 2); err != nil {
		t.Fatalf(`Remove("ink", 2) = %v`, err)
	}
	if err := inv.Remove("pen", 3); err != nil {
		t.Fatalf(`Remove("pen", 3) = %v`, err)
	}
	want := []Item{{"cap", 1}, {"pen", 12}}
	if got := inv.Items(); !slices.Equal(got, want) {
		t.Errorf("Items() = %v, want %v (sorted, ink removed at 0)", got, want)
	}
}

func TestInventoryErrors(t *testing.T) {
	var inv Inventory
	if err := inv.Add("pen", 0); err == nil {
		t.Errorf(`Add("pen", 0) should fail`)
	}
	inv.Add("pen", 1)
	if err := inv.Remove("pen", 2); err == nil {
		t.Errorf(`Remove("pen", 2) with only 1 should fail`)
	}
	if err := inv.Remove("ink", 1); err == nil {
		t.Errorf(`Remove("ink", 1) of a missing SKU should fail`)
	}
	for _, qty := range []int{0, -5} {
		if err := inv.Remove("pen", qty); err == nil {
			t.Errorf(`Remove("pen", %d) should fail`, qty)
		}
	}
	if got := inv.Items(); !slices.Equal(got, []Item{{"pen", 1}}) {
		t.Errorf("after the failed calls Items() = %v, want [{pen 1}]", got)
	}
}

func TestItemsIsACopy(t *testing.T) {
	var inv Inventory
	inv.Add("pen", 1)
	inv.Items()[0].Qty = 100
	if got := inv.Items()[0].Qty; got != 1 {
		t.Errorf("changing the result of Items changed the inventory (Qty %d)", got)
	}
}
