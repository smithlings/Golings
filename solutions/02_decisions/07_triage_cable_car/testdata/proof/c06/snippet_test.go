package c06

import "testing"

func TestSilentSensor(t *testing.T) {
	if MayLeave(Door{Side: "front", Closed: true}, Door{}) || !MayLeave(Door{Closed: true}, Door{Closed: true}) {
		t.Error("not as the key says")
	}
}
