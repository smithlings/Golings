// Sound: a few goroutines with many calls each, and a channel to wait for them.

package racewitness

import (
	"testing"
	"time"
)

func TestConcurrentTouch(t *testing.T) {
	s := NewStore()
	now := time.Now()
	done := make(chan bool)
	for range 4 {
		go func() {
			for range 1000 {
				s.Touch("sess-1", now)
				s.Get("sess-1")
			}
			done <- true
		}()
	}
	for range 4 {
		<-done
	}
}
