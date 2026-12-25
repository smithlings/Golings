package c09

import "testing"

func TestNoReport(t *testing.T) {
	if !MayStart(Rope{Guard: "Mia"}, Rope{}) || MayStart(Rope{Blocked: true}, Rope{}) {
		t.Error("not as the key says")
	}
}
