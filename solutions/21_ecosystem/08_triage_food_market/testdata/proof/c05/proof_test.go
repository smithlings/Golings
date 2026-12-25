package c05

import (
	"context"
	"sync"
	"testing"
	"time"
)

type Market struct {
	stalls []string
	photo  chan struct{}
	once   sync.Once
}

// loadPrices is still at work when the first photo starts.
func (m *Market) loadPrices(context.Context) error {
	<-m.photo
	return nil
}

func (m *Market) loadPhoto(context.Context, string) error {
	m.once.Do(func() { close(m.photo) })
	return nil
}

// The goroutine with the prices gives back a place that it never took. One of the
// others then waits forever to give back its own.
func TestRefreshNeverReturns(t *testing.T) {
	m := &Market{stalls: []string{"cheese", "bread", "fish"}, photo: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- m.Refresh(context.Background()) }()
	select {
	case err := <-done:
		t.Errorf("Refresh returned %v, want it to hang", err)
	case <-time.After(300 * time.Millisecond):
	}
}
