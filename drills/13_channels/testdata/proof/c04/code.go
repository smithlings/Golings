package c04

import (
	"errors"
	"time"
)

func Temperature(read func() float64) (float64, error) {
	got := make(chan float64, 1)
	go func() { got <- read() }()
	select {
	case t := <-got:
		return t, nil
	case <-time.After(5 * time.Second):
		return 0, errors.New("no answer from the sensor")
	}
}
