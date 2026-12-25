package parking

import "testing"

func TestFee(t *testing.T) {
	check := func(minutes, want int) {
		if got := Fee(minutes); got != want {
			t.Errorf("Fee(%d) = %d, want %d", minutes, got, want)
		}
	}
	check(15, 0)
	check(16, 200)
	check(60, 200)
	check(61, 450)
	check(180, 450)
	check(181, 1200)
}
