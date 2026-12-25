package c05

import "testing"

func TestTaxOnBread(t *testing.T) {
	for _, cents := range []int{100, 400, 1200} {
		want := cents * breadTaxPercent / 100
		if got := Tax(cents); got != want {
			t.Errorf("Tax(%d) = %d, want %d", cents, got, want)
		}
	}
}
