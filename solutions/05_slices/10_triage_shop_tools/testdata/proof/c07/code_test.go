package c07

import (
	"slices"
	"testing"
)

func TestReordersTheCallersSlice(t *testing.T) {
	charged := []int{900, 100, 500}
	if got := Median(charged); got != 500 {
		t.Errorf("Median = %d", got)
	}
	if !slices.Equal(charged, []int{100, 500, 900}) {
		t.Errorf("the caller's slice is %v, want it sorted", charged)
	}
}
