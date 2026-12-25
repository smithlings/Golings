package prices

import "testing"

func TestPrice(t *testing.T) {
	d := New(func(product, currency string) (int, error) { return 1240, nil })
	if got, err := d.Price("lamp", "EUR"); err != nil || got != 1240 {
		t.Errorf("Price = %d, %v, want 1240", got, err)
	}
}
