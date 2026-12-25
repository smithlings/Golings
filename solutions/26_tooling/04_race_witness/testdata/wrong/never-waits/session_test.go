// Wrong: starts the goroutines and returns without waiting for them

package racewitness

import (
	"fmt"
	"testing"
	"time"
)

func TestTouchThenGet(t *testing.T) {
	s := NewStore()
	now := time.Date(2026, 3, 14, 9, 0, 0, 0, time.UTC)
	s.Touch("sess-1", now)
	if got, ok := s.Get("sess-1"); !ok || !got.Equal(now) {
		t.Errorf("Get(sess-1) = %v, %t, want %v, true", got, ok, now)
	}
}

func TestConcurrentTouch(t *testing.T) {
	s := NewStore()
	now := time.Date(2026, 3, 14, 9, 0, 0, 0, time.UTC)
	for i := range 8 {
		id := fmt.Sprintf("sess-%d", i)
		go s.Touch(id, now)
		go s.Get(id)
	}
}
