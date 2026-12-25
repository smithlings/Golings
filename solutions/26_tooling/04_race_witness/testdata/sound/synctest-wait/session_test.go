// Sound: waits with synctest.Wait instead of a WaitGroup.

package racewitness

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestConcurrentTouch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStore()
		for range 8 {
			go s.Touch("sess-1", time.Now())
		}
		synctest.Wait()
	})
}
