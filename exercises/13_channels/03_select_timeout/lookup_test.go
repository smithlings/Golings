package selecttimeout

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// synctest.Test runs the test in a bubble with a fake clock: time.After(5s)
// fires as soon as every goroutine in the bubble is blocked, so this test
// takes microseconds. If everything blocks forever, the test fails.

func TestLookupAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		answers := make(chan string, 1)
		go func() {
			time.Sleep(100 * time.Millisecond)
			answers <- "93.184.216.34"
		}()
		got, err := Lookup(answers, time.Second)
		if err != nil || got != "93.184.216.34" {
			t.Errorf("Lookup = %q, %v, want the answer and nil", got, err)
		}
	})
}

func TestLookupTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err := Lookup(make(chan string), 5*time.Second)
		if !errors.Is(err, ErrTimeout) {
			t.Errorf("Lookup with no answer returned %v, want ErrTimeout", err)
		}
		if waited := time.Since(start); waited != 5*time.Second {
			t.Errorf("Lookup waited %v, want the full 5s timeout", waited)
		}
	})
}
