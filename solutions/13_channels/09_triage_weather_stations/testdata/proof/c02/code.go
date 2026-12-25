package c02

import "context"

func Record(ctx context.Context, readings <-chan float64, save func(float64)) {
	for {
		select {
		case <-ctx.Done():
			return
		case celsius := <-readings:
			save(celsius)
		}
	}
}
