package inventory

import (
	"slices"
	"strings"
	"testing"
)

type item struct {
	SKU string
	Qty int
}

func TestPluckMethod(t *testing.T) {
	stock := Of(item{"A-1", 3}, item{"B-2", 0}, item{"C-3", 12})

	skus := stock.Pluck(func(i item) string { return i.SKU })
	if got := skus.Items(); !slices.Equal(got, []string{"A-1", "B-2", "C-3"}) {
		t.Errorf("Pluck(SKU) = %v", got)
	}

	lower := skus.Pluck(strings.ToLower)
	if got := lower.Items(); !slices.Equal(got, []string{"a-1", "b-2", "c-3"}) {
		t.Errorf("Pluck(strings.ToLower) = %v", got)
	}
}
