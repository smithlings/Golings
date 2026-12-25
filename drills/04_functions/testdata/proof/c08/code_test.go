package c08

import "testing"

func TestWithVotes(t *testing.T) {
	if got := Stars(5, 4, 4); got != 4 {
		t.Errorf("Stars(5, 4, 4) = %d, want 4", got)
	}
}

func TestWithoutVotes(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Stars() did not panic")
		}
	}()
	Stars()
}
