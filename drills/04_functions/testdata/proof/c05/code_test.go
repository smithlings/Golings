package c05

import "testing"

func TestLinesAreHeldToTheEnd(t *testing.T) {
	taken, most := 0, 0
	call := func(string) func() {
		taken++
		most = max(most, taken)
		return func() { taken-- }
	}
	Interviews(make([]string, 12), call, func(string) {})
	if most != 12 || taken != 0 {
		t.Errorf("%d lines at once and %d at the end, want 12 and 0", most, taken)
	}
}
