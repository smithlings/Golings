package c02

import "testing"

func TestFirstBasketPanics(t *testing.T) {
	if len(Harvest(nil)) != 0 {
		t.Error("no baskets")
	}
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	Harvest([]Basket{{"beans", 300}})
}
