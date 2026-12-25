package passrate

import (
	"math"
	"testing"
)

func TestPassRate(t *testing.T) {
	tests := []struct {
		name          string
		passed, total int
		want          float64
	}{
		{"all", 5, 5, 100},
		{"none", 0, 5, 0},
		{"three of four", 3, 4, 75},
		{"one of three", 1, 3, 33.3333},
		{"two of three", 2, 3, 66.6667},
		{"one of eight", 1, 8, 12.5},
		{"empty build", 0, 0, 0},
		{"large counts", 999_999, 1_000_000, 99.9999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PassRate(tt.passed, tt.total)
			if math.Abs(got-tt.want) > 0.001 {
				t.Errorf("PassRate(%d, %d) = %v, want %v", tt.passed, tt.total, got, tt.want)
			}
		})
	}
}
