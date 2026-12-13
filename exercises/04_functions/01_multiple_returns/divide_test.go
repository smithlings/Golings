package divide

import (
	"errors"
	"testing"
)

func TestSplit(t *testing.T) {
	share, leftover, err := Split(1000, 3)
	if err != nil || share != 333 || leftover != 1 {
		t.Errorf("Split(1000, 3) = %d, %d, %v; want 333, 1, nil", share, leftover, err)
	}
	for _, ways := range []int{0, -2} {
		share, leftover, err := Split(1000, ways)
		if !errors.Is(err, ErrZeroWays) {
			t.Errorf("Split(1000, %d) error = %v, want ErrZeroWays", ways, err)
		}
		if share != 0 || leftover != 0 {
			t.Errorf("Split(1000, %d) = %d, %d; want 0, 0 alongside the error", ways, share, leftover)
		}
	}
}
