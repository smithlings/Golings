package c09

import "testing"

func TestBest(t *testing.T) {
	for _, tt := range []struct {
		points []int
		want   int
		ok     bool
	}{{[]int{-5, -3, -9}, -3, true}, {[]int{4, 0, 7}, 7, true}, {nil, 0, false}, {[]int{0}, 0, true}} {
		if got, ok := Best(tt.points); got != tt.want || ok != tt.ok {
			t.Errorf("Best(%v) = %v, %v", tt.points, got, ok)
		}
	}
}
