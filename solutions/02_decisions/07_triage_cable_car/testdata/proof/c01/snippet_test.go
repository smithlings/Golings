package c01

import "testing"

func TestIceOnTheMeter(t *testing.T) {
	if !MustStop("61") || MustStop("60") {
		t.Error("the two readings around the limit are not as the key says")
	}
	if MustStop("---") {
		t.Error("an unreadable line stops the motor, so the key is wrong")
	}
}
