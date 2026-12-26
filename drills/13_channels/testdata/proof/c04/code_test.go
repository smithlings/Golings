package c04

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestReadThatGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if _, err := Temperature(func() float64 { time.Sleep(time.Minute); return 0 }); err == nil {
			t.Error("no error")
		}
		time.Sleep(time.Hour)
		// The test fails if the goroutine is still there now.
	})
}

func TestReadThatWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pulledOut := make(chan float64)
		ended := false
		if _, err := Temperature(func() float64 {
			defer func() { ended = true }()
			return <-pulledOut
		}); err == nil {
			t.Error("no error")
		}
		time.Sleep(24 * time.Hour)
		if ended {
			t.Error("the goroutine has ended")
		}
		pulledOut <- 0
	})
}
