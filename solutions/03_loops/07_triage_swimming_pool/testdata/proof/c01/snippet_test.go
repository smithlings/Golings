package c01

import "testing"

func TestPrice(t *testing.T) {
	for minutes := range 500 {
		if got := Price(minutes); got != (minutes+29)/30*200 {
			t.Errorf("Price(%d) = %d", minutes, got)
		}
	}
}
