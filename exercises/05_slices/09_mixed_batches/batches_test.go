package batches

import (
	"fmt"
	"slices"
	"testing"
)

func TestBatches(t *testing.T) {
	ids := []int{15, 4, 8, 4, 42, 16, 23, 8}
	got, err := Batches(ids, 3)
	if err != nil {
		t.Fatalf("Batches returned error %v", err)
	}
	want := []string{"4,8,15", "16,23,42"}
	if !slices.Equal(got, want) {
		t.Errorf("Batches = %q, want %q", got, want)
	}
	if ids[0] != 15 {
		t.Errorf("Batches reordered the caller's slice")
	}
}

func TestBatchesUneven(t *testing.T) {
	got, err := Batches([]int{3, 1, 2}, 2)
	if want := []string{"1,2", "3"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("Batches = %q, %v; want %q, nil", got, err, want)
	}
}

func TestBatchesBadSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		t.Run(fmt.Sprintf("size %d", size), func(t *testing.T) {
			if got, err := Batches([]int{1}, size); err == nil {
				t.Errorf("Batches([1], %d) = %q, nil; want an error", size, got)
			}
		})
	}
}
