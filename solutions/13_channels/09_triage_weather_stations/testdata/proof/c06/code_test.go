package c06

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// wait returns how long Ask waits for a hub that takes the question and never
// replies. The visitor leaves after an hour.
func wait(t *testing.T, limit time.Duration) (waited time.Duration) {
	synctest.Test(t, func(t *testing.T) {
		h := &Hub{questions: make(chan question)}
		go func() { <-h.questions }()
		ctx, leave := context.WithTimeout(t.Context(), time.Hour)
		defer leave()
		if limit > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, limit)
			defer cancel()
		}
		start := time.Now()
		if _, err := h.Ask(ctx, "Alp"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Ask = %v", err)
		}
		waited = time.Since(start)
	})
	return waited
}

func TestTheContextDecides(t *testing.T) {
	if got := wait(t, 2*time.Second); got != 2*time.Second {
		t.Errorf("with a deadline: %v", got)
	}
	if got := wait(t, 0); got != time.Hour {
		t.Errorf("without one: %v", got)
	}
}
