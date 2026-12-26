package prices

import "testing"

func TestPrice(t *testing.T) {
	d := New(func(product, currency string) (int, error) { return 1240, nil })
	if got, err := d.Price("lamp", "EUR"); err != nil || got != 1240 {
		t.Errorf("Price = %d, %v, want 1240", got, err)
	}
}

func TestPriceAsksOnce(t *testing.T) {
	asked := 0
	d := New(func(product, currency string) (int, error) {
		asked++
		return 1240, nil
	})
	for range 3 {
		if got, err := d.Price("lamp", "EUR"); err != nil || got != 1240 {
			t.Errorf("Price = %d, %v, want 1240", got, err)
		}
	}
	if asked != 1 || d.Count() != 1 {
		t.Errorf("asked %d times and know %d prices, want 1 and 1", asked, d.Count())
	}
	d.Forget("la")
	if d.Count() != 0 {
		t.Errorf("know %d prices after Forget, want 0", d.Count())
	}
}
