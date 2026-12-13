package money

import "testing"

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum(ints) = %d, want 6", got)
	}
	if got := Sum([]Cents{1999, 250, 1}); got != Cents(2250) {
		t.Errorf("Sum(cents) = %d, want 2250", got)
	}
	if got := Sum([]Celsius{20.5, 1.5}); got != Celsius(22) {
		t.Errorf("Sum(celsius) = %v, want 22", got)
	}
}
