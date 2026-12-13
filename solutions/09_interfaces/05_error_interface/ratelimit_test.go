package ratelimit

import (
	"testing"
	"time"
)

func TestTake(t *testing.T) {
	if err := Take(5); err != nil {
		t.Errorf("Take(5) = %v, want nil", err)
	}
	err := Take(0)
	if err == nil {
		t.Fatal("Take(0) = nil, want a *RateLimitError")
	}
	if got := err.Error(); got != "rate limited: retry after 30s" {
		t.Errorf("message = %q, want %q", got, "rate limited: retry after 30s")
	}
	rl, ok := err.(*RateLimitError)
	if !ok || rl.RetryAfter != 30*time.Second {
		t.Errorf("the caller could not read RetryAfter from %#v", err)
	}
}
