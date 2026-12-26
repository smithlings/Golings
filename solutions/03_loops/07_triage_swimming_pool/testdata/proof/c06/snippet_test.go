package c06

import (
	"slices"
	"testing"
)

func TestNight(t *testing.T) {
	var got []int
	Night(func(hour int) { got = append(got, hour) })
	if !slices.Equal(got, []int{22, 23, 0, 1, 2, 3, 4, 5}) {
		t.Errorf("the pump starts at %v", got)
	}
}
