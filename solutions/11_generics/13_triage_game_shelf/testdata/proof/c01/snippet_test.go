package c01

import "testing"

func TestZeroTwice(t *testing.T) {
	if r := map[string]int{"Ludo": 0}; Rating(r, "Ludo") != Rating(r, "Chess") {
		t.Error("not as the key says")
	}
}
