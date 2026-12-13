package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestNotifyIsPaced(t *testing.T) {
	var sent []string
	n := NewNotifier(50, 1, func(msg string) { sent = append(sent, msg) })

	start := time.Now()
	err := n.Notify(t.Context(), []string{"a", "b", "c", "d", "e", "f"})
	took := time.Since(start)

	if err != nil || len(sent) != 6 {
		t.Fatalf("Notify = %v with %d sent; want nil and 6 sent", err, len(sent))
	}
	// 6 sends at 50 per second with a burst of 1: the first is free, then 5 waits of 20ms.
	if took < 90*time.Millisecond {
		t.Errorf("6 sends at 50/s took %v; want at least 100ms: wait on the limiter before each send", took)
	}
}

func TestNotifyHonoursContext(t *testing.T) {
	var sent int
	n := NewNotifier(1, 1, func(string) { sent++ })
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	err := n.Notify(ctx, []string{"a", "b", "c"})
	if err == nil {
		t.Fatalf("Notify at 1/s with a 50ms deadline returned no error. Wait reports a deadline it cannot meet")
	}
	if sent != 1 {
		t.Errorf("sent %d messages before the deadline, want 1", sent)
	}
}
