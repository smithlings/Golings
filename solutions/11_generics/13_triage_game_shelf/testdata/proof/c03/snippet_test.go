package c03

import "testing"

func TestMinutesAndHours(t *testing.T) {
	if got := Average([]int{45, 50}); got != 47 {
		t.Errorf("minutes: %v", got)
	}
	if got := Average([]float64{1.5, 2}); got != 1.75 {
		t.Errorf("hours: %v", got)
	}
}
