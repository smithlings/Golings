package c04

import "time"

func Watch(readings <-chan float64, alarm func()) {
	for {
		select {
		case _, ok := <-readings:
			if !ok {
				return
			}
		case <-time.After(10 * time.Minute):
			alarm()
		}
	}
}
