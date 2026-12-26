package cart

import (
	"slices"
	"testing"
)

func TestAdd(t *testing.T) {
	var c Cart
	c.Add("coffee", 450)
	c.Add("bagel", 300)
	if c.Count() != 2 || c.TotalCents != 750 {
		t.Errorf("cart has %d items totalling %d cents, want 2 and 750: Add changed a copy", c.Count(), c.TotalCents)
	}
}

func TestRestore(t *testing.T) {
	c := Restore([]Line{{"coffee", 450}, {"bagel", 300}, {"juice", 380}})
	if want := []string{"coffee", "bagel", "juice"}; !slices.Equal(c.Items, want) || c.TotalCents != 1130 {
		t.Errorf("Restore returned a cart with %v for %d cents, want %v for 1130", c.Items, c.TotalCents, want)
	}
}

type wishList map[string]int

func (w wishList) Add(item string, cents int) { w[item] = cents }

func TestAddAllWithAnotherType(t *testing.T) {
	w := wishList{}
	AddAll(w, []Line{{"tent", 18900}, {"stove", 4500}})
	if len(w) != 2 || w["stove"] != 4500 {
		t.Errorf("AddAll on a wish list left %v in it, want the tent and the stove", w)
	}
}
