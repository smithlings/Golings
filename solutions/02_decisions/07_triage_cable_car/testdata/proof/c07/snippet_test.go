package c07

import "testing"

func TestOrderOfTheCoins(t *testing.T) {
	if Paid(0.50, 0.20, 0.10, 0.80) || !Paid(0.10, 0.20, 0.50, 0.80) {
		t.Error("not as the key says")
	}
}
