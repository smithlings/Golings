package c01

import "testing"

func TestCountsEverySoldSeat(t *testing.T) {
	hall := NewHall(80)
	for _, seat := range []string{"C12", "C13", "C12"} {
		hall.SetSold(seat)
	}
	if got := hall.GetFree(); got != 78 {
		t.Errorf("GetFree = %d, want 78", got)
	}
}
