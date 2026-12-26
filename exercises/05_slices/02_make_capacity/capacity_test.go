package capacity

import (
	"slices"
	"testing"
)

func TestSquares(t *testing.T) {
	got := Squares(4)
	want := []int{1, 4, 9, 16}
	if !slices.Equal(got, want) {
		t.Fatalf("Squares(4) = %v, want %v", got, want)
	}
	if cap(got) != 4 {
		t.Errorf("cap = %d, want 4: the slice grew past its first allocation", cap(got))
	}
}

func TestPositive(t *testing.T) {
	for _, tt := range []struct{ nums, want []int }{
		{[]int{3, -1, 0, 7}, []int{3, 7}},
		{[]int{5, 6}, []int{5, 6}},
		{[]int{-5, 0}, nil},
		{nil, nil},
	} {
		nums := slices.Clone(tt.nums)
		if got := Positive(nums); !slices.Equal(got, tt.want) {
			t.Errorf("Positive(%v) = %v, want %v", tt.nums, got, tt.want)
		}
		if !slices.Equal(nums, tt.nums) {
			t.Errorf("Positive changed its argument from %v to %v", tt.nums, nums)
		}
	}
}

func TestPositiveAllocatesOnce(t *testing.T) {
	nums := slices.Repeat([]int{7}, 50_000)
	allocs := testing.AllocsPerRun(10, func() { Positive(nums) })
	if allocs > 1 {
		t.Errorf("Positive allocated %.0f times for %d numbers, want at most 1: each time append ran out of room it copied everything into a new array", allocs, len(nums))
	}
	if got := cap(Positive(nums[:10])); got > 100 {
		t.Errorf("Positive made room for %d numbers when it got 10: choose the capacity from nums, not a fixed one", got)
	}
}
