package c03

import (
	"context"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type streets struct{ asked atomic.Int32 }

func (s *streets) Known(context.Context, string) (bool, error) {
	s.asked.Add(1)
	return true, nil
}

type Market struct{ streets *streets }

func TestAHundredAtOnceAllPass(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &Market{&streets{}}
		start := time.Now()
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				m.CheckStreet(httptest.NewRecorder(), httptest.NewRequest("GET", "/street?street=Mill+Lane", nil))
			})
		}
		wg.Wait()
		if n, took := m.streets.asked.Load(), time.Since(start); n != 100 || took != 0 {
			t.Errorf("%d questions in %v, want all 100 at once", n, took)
		}
	})
}
