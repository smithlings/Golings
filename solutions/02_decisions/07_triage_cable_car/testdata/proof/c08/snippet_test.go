package c08

import "testing"

func TestNeverOn(t *testing.T) {
	for hour := range 24 {
		if LampsOn(hour) {
			t.Errorf("LampsOn(%d) is true", hour)
		}
	}
}
