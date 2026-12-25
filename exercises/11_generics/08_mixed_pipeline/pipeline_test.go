package pipeline

import (
	"maps"
	"slices"
	"testing"
)

var orders = []Order{
	{"o-1", "acme", 1200, true},
	{"o-2", "globex", 800, false},
	{"o-3", "acme", 300, true},
	{"o-4", "initech", 4500, true},
	{"o-5", "globex", 150, true},
}

func paid(o Order) bool { return o.Paid }

func TestPipeline(t *testing.T) {
	groups := GroupBy(Filter(slices.Values(orders), paid), func(o Order) string { return o.Customer })
	if got := slices.Sorted(maps.Keys(groups)); !slices.Equal(got, []string{"acme", "globex", "initech"}) {
		t.Fatalf("customers = %v, want [acme globex initech]", got)
	}
	var ids []string
	for _, o := range groups["acme"] {
		ids = append(ids, o.ID)
	}
	if !slices.Equal(ids, []string{"o-1", "o-3"}) {
		t.Errorf("acme orders = %v, want [o-1 o-3] in arrival order", ids)
	}
	if len(groups["globex"]) != 1 {
		t.Errorf("globex has %d paid orders, want 1: o-2 is unpaid", len(groups["globex"]))
	}
}

func TestFilterStopsEarly(t *testing.T) {
	var first []string
	for o := range Filter(slices.Values(orders), paid) {
		first = append(first, o.ID)
		if len(first) == 2 {
			break
		}
	}
	if !slices.Equal(first, []string{"o-1", "o-3"}) {
		t.Errorf("first two paid orders = %v, want [o-1 o-3]", first)
	}
}

func TestFilterIsLazy(t *testing.T) {
	pulled := 0
	source := func(yield func(Order) bool) {
		for _, o := range orders {
			pulled++
			if !yield(o) {
				return
			}
		}
	}
	seq := Filter(source, paid)
	if pulled != 0 {
		t.Errorf("Filter pulled %d orders before anyone ranged over its result, want 0", pulled)
	}
	for range seq {
		break
	}
	if pulled != 1 {
		t.Errorf("a loop that stopped at the first paid order pulled %d orders, want 1", pulled)
	}
}
