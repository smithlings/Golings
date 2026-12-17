package untestedbranch

import (
	"errors"
	"testing"
)

func TestFee(t *testing.T) {
	tests := []struct {
		name   string
		region string
		order  int
		want   int
	}{
		{"small order", "CA", 1200, 499},
		{"large order", "NY", 9000, 0},
		{"at the threshold", "NY", 5000, 0},
		{"remote small order", "AK", 1200, 998},
		{"remote between thresholds", "HI", 9000, 998},
		{"remote large order", "PR", 15000, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Fee(tc.region, tc.order)
			if err != nil {
				t.Fatalf("Fee(%q, %d): %v", tc.region, tc.order, err)
			}
			if got != tc.want {
				t.Errorf("Fee(%q, %d) = %d, want %d", tc.region, tc.order, got, tc.want)
			}
		})
	}
	t.Run("no region", func(t *testing.T) {
		if _, err := Fee("", 1200); !errors.Is(err, ErrNoRegion) {
			t.Errorf("Fee(\"\", 1200) error = %v, want ErrNoRegion", err)
		}
	})
}
