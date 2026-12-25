package c05

import "testing"

func TestStaysAtZero(t *testing.T) {
	if got := PercentPacked(3, 4); got != 0 {
		t.Errorf("PercentPacked(3, 4) = %d", got)
	}
	if got := PercentPacked(4, 4); got != 100 {
		t.Errorf("PercentPacked(4, 4) = %d", got)
	}
}
