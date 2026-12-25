package c03

import "testing"

func TestNewLift(t *testing.T) {
	if got := Row(Lift{Name: "north"}); got != "north: <nil>" {
		t.Errorf("got %q", got)
	}
	if got := Row(Lift{Name: "north", Serviced: &Date{2026, 3, 1}}); got != "north: 2026-03-01" {
		t.Errorf("got %q", got)
	}
}
