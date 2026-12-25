package parking

import "testing"

func TestFee(t *testing.T) {
	check := func(minutes, hour int, card string, want int) {
		if got := Fee(minutes, hour, card); got != want {
			t.Errorf("Fee(%d, %d, %q) = %d, want %d", minutes, hour, card, got, want)
		}
	}
	check(15, 10, "", 0)
	check(16, 10, "", 200)
	check(60, 10, "", 200)
	check(61, 10, "", 450)
	check(180, 10, "", 450)
	check(181, 10, "", 1200)

	check(200, 17, "", 1200)
	check(200, 18, "", 300)
	check(200, 10, "library", 1200)
}
