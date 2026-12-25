package c06

import "testing"

func TestNeverReady(t *testing.T) {
	if err := Ready(false, false); err == nil {
		t.Error("nil, although the pointer is wrapped")
	}
}
