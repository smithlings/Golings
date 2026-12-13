package builtins

import (
	"slices"
	"testing"
)

func TestClamp(t *testing.T) {
	cases := []struct{ v, want int }{{-5, 0}, {50, 50}, {250, 100}}
	for _, c := range cases {
		if got := Clamp(c.v, 0, 100); got != c.want {
			t.Errorf("Clamp(%d, 0, 100) = %d, want %d", c.v, got, c.want)
		}
	}
}

func TestReset(t *testing.T) {
	counters := []int{3, 1, 4}
	Reset(counters)
	if !slices.Equal(counters, []int{0, 0, 0}) {
		t.Errorf("after Reset counters = %v, want [0 0 0]: setting the parameter to nil does not reach the caller", counters)
	}
}
