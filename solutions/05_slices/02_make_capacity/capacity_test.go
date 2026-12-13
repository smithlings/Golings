package capacity

import (
	"slices"
	"testing"
)

func TestSquares(t *testing.T) {
	got := Squares(4)
	want := []int{1, 4, 9, 16}
	if !slices.Equal(got, want) {
		t.Fatalf("Squares(4) = %v, want %v: make([]int, n) already holds n zeros", got, want)
	}
	if cap(got) != 4 {
		t.Errorf("cap = %d, want 4: allocate the capacity up front", cap(got))
	}
}
