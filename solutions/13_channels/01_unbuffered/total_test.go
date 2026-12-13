package unbuffered

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]int{1999, 500, 1}); got != 2500 {
		t.Errorf("Total = %d cents, want 2500: receive the sum from the channel", got)
	}
	if got := Total(nil); got != 0 {
		t.Errorf("Total(nil) = %d, want 0", got)
	}
}
