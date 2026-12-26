package c03

import "testing"

func TestFreeLocker(t *testing.T) {
	if FreeLocker(nil) != 0 || FreeLocker([]bool{true, true}) != 0 || FreeLocker([]bool{false}) != 1 || FreeLocker([]bool{true, true, false}) != 3 {
		t.Error("not as the key says")
	}
}
