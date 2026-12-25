package c05

import "testing"

func TestSharedCounter(t *testing.T) {
	c := VoteCounters(2)
	c[0]()
	c[0]()
	if got := c[1](); got != 3 {
		t.Errorf("first vote for the second song = %d, want 3", got)
	}
}
