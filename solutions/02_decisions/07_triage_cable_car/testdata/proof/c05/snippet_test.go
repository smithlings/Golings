package c05

import "testing"

func TestZeroIsAlwaysEight(t *testing.T) {
	if Limit(0) != 8 || Limit(4) != 4 {
		t.Error("not as the key says")
	}
}
