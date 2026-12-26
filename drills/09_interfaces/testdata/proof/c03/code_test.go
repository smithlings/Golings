package c03

import "testing"

func TestReport(t *testing.T) {
	if got := Report(Lift{}); got != "all is well" {
		t.Error(got)
	}
	if got := Report(Lift{DoorStuck: true}); got != "please repair: door is broken" {
		t.Error(got)
	}
}
