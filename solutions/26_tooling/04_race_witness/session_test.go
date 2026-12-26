package racewitness

import (
	"fmt"
	"sync"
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
	var wg sync.WaitGroup
	for i := range 8 {
		id := fmt.Sprintf("sess-%d", i)
		wg.Go(func() { s.Touch(id, now) })
		wg.Go(func() { s.Get(id) })
	}
	wg.Wait()
}
