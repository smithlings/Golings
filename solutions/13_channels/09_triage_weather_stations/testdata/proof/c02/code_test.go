package c02

import (
	"context"
	"testing"
)

func TestSavesZerosAfterTheEvening(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	readings := make(chan float64, 2)
	readings <- 4.5
	readings <- 3.5
	close(readings)
	var saved []float64
	Record(ctx, readings, func(celsius float64) {
		if saved = append(saved, celsius); len(saved) == 1000 {
			cancel()
		}
	})
	if len(saved) < 1000 || saved[1] != 3.5 || saved[2] != 0 || saved[999] != 0 {
		t.Errorf("%d saved, starting %v, want zeros without end", len(saved), saved[:min(4, len(saved))])
	}
}
