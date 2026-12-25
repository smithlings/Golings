package c04

import "testing"

func TestStillMinusOne(t *testing.T) {
	temps := []int{27, -1, 31}
	if HideRepairs(temps); temps[1] != -1 {
		t.Error("the list was changed, so the key is wrong")
	}
}
