package builtins

import (
	"slices"
	"testing"
)

func TestClamp(t *testing.T) {
	cases := []struct{ v, lo, hi, want int }{
		{-5, 0, 100, 0},
		{50, 0, 100, 50},
		{250, 0, 100, 100},
		{3, 10, 20, 10},
	}
	for _, c := range cases {
		if got := Clamp(c.v, c.lo, c.hi); got != c.want {
			t.Errorf("Clamp(%d, %d, %d) = %d, want %d", c.v, c.lo, c.hi, got, c.want)
		}
	}
}

func TestQuietest(t *testing.T) {
	cases := []struct {
		counters []int
		want     int
	}{
		{[]int{31, 12, 40}, 12},
		{[]int{7}, 7},
		{[]int{5, 0, 9}, 0},
		{[]int{2000, 1500}, 1500},
	}
	for _, c := range cases {
		counters := slices.Clone(c.counters)
		if got := Quietest(counters); got != c.want {
			t.Errorf("Quietest(%v) = %d, want %d", c.counters, got, c.want)
		}
		if !slices.Equal(counters, c.counters) {
			t.Errorf("after Quietest(%v) the caller has %v, and nothing should have changed", c.counters, counters)
		}
	}
}

func TestReset(t *testing.T) {
	cases := []struct {
		room int
		want []int
	}{
		{0, []int{0, 0, 0, 0}},
		{2, []int{3, 1, 0, 0}},
		{4, []int{3, 1, 4, 1}},
	}
	for _, c := range cases {
		counters := []int{3, 1, 4, 1}
		Reset(counters, c.room)
		if !slices.Equal(counters, c.want) {
			t.Errorf("after Reset from room %d the caller has %v, want %v", c.room, counters, c.want)
		}
	}
}
