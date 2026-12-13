package cart

import "testing"

func TestAdd(t *testing.T) {
	var c Cart
	c.Add("coffee", 450)
	c.Add("bagel", 300)
	if c.Count() != 2 || c.TotalCents != 750 {
		t.Errorf("cart has %d items totalling %d cents, want 2 and 750: a value receiver changes a copy", c.Count(), c.TotalCents)
	}
}
