package c05

import "testing"

func TestTheExtraStays(t *testing.T) {
	standard := Set[string]{items: map[string]bool{"Chess": true}}
	Box(standard, "Ludo")
	if friday := Box(standard, "Go"); len(friday.items) != 3 {
		t.Errorf("%v", friday.items)
	}
}
