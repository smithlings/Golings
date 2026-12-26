package untestedbranch

import "testing"

func TestFee(t *testing.T) {
	tests := []struct {
		name   string
		region string
		order  int
		want   int
	}{
		{"small order", "CA", 1200, 499},
		{"large order", "NY", 9000, 0},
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
}
