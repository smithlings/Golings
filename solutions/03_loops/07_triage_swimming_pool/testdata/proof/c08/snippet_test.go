package c08

import "testing"

func TestLeavesOutZero(t *testing.T) {
	if Average([]int{100, 0, 50}) != 75 || Average([]int{0}) != 0 || Average(nil) != 0 {
		t.Error("not as the key says")
	}
}
