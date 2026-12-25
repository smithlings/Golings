package c07

import "testing"

func TestStuckAtTheClosedLane(t *testing.T) {
	asked, cleaned := 0, 0
	defer func() {
		if recover() == nil || cleaned != 1 {
			t.Errorf("%d lanes were cleaned, and the loop did end", cleaned)
		}
	}()
	Clean(5, func(lane int) bool {
		if asked++; asked > 1000 {
			panic("stop")
		}
		return lane == 2
	}, func(int) { cleaned++ })
}
