package orders

import (
	"slices"
	"testing"
)

var sample = []Order{
	{"A1", 500, true},
	{"A2", 12000, false},
	{"A3", 9900, true},
	{"A4", 15000, true},
}

func ids(orders []Order) []string {
	var out []string
	for _, o := range orders {
		out = append(out, o.ID)
	}
	return out
}

func TestFilter(t *testing.T) {
	if got := ids(Filter(sample, Paid)); !slices.Equal(got, []string{"A1", "A3", "A4"}) {
		t.Errorf("Filter(sample, Paid) = %q, want A1 A3 A4", got)
	}
	if got := ids(Filter(sample, MinTotal(10000))); !slices.Equal(got, []string{"A2", "A4"}) {
		t.Errorf("Filter(sample, MinTotal(10000)) = %q, want A2 A4", got)
	}
	large := MinTotal(10000)
	both := func(o Order) bool { return Paid(o) && large(o) }
	if got := ids(Filter(sample, both)); !slices.Equal(got, []string{"A4"}) {
		t.Errorf("Filter with a combined predicate = %q, want A4", got)
	}
}
