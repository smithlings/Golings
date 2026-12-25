package c04

import "testing"

func TestParsePriceRejectsTypos(t *testing.T) {
	for _, text := range []string{"4.2x", "four", "4,20", ""} {
		price, _ := ParsePrice(text)
		if price != 0 {
			t.Errorf("ParsePrice(%q) = %d, want it rejected", text, price)
		}
	}
}
