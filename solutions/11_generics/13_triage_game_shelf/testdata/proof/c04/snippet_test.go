package c04

import (
	"slices"
	"testing"
)

func TestTheCallersListIsSorted(t *testing.T) {
	bought := []int{1999, 1959, 2016}
	got := ByKey(bought, func(y int) int { return y })
	if !slices.Equal(got, []int{1959, 1999, 2016}) || !slices.Equal(bought, got) {
		t.Errorf("got %v, bought %v", got, bought)
	}
}
