package c09

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type Page struct{ Groups, Offers []string }

type Market struct {
	wide  bool
	busy  atomic.Int32
	three chan struct{}
}

// page has five groups in a wide market, with five more in each of them. Three of
// them load at the same time.
func (m *Market) page(_ context.Context, name string) (Page, error) {
	switch {
	case name == "all" && m.wide:
		return Page{Groups: []string{"g1", "g2", "g3", "g4", "g5"}}, nil
	case name == "all":
		return Page{Groups: []string{"cheese"}, Offers: []string{"box"}}, nil
	case strings.HasPrefix(name, "g"):
		if m.busy.Add(1) == 3 {
			close(m.three)
		}
		<-m.three
		return Page{Groups: []string{"a", "b", "c", "d", "e"}}, nil
	}
	return Page{Offers: []string{"gouda", "brie"}}, nil
}

func TestASmallMarketIsCounted(t *testing.T) {
	if n, err := new(Market).CountOffers(t.Context()); n != 3 || err != nil {
		t.Errorf("CountOffers = %d, %v; want 3", n, err)
	}
}

func TestAWideOneHangs(t *testing.T) {
	m := &Market{wide: true, three: make(chan struct{})}
	done := make(chan int64, 1)
	go func() {
		n, _ := m.CountOffers(context.Background())
		done <- n
	}()
	select {
	case n := <-done:
		t.Errorf("CountOffers returned %d, want it to hang", n)
	case <-time.After(300 * time.Millisecond):
	}
}
