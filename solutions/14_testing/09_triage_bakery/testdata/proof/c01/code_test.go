package c01

import (
	"slices"
	"testing"
)

func TestSortedLeavesTheOrdersAlone(t *testing.T) {
	orders := []string{"rye", "bun", "baguette"}
	before := orders
	Sorted(orders)
	if !slices.Equal(orders, before) {
		t.Errorf("orders = %v, want them still %v", orders, before)
	}
}
