package ping

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClientHasTimeout(t *testing.T) {
	if got := NewClient().Timeout; got != 10*time.Second {
		t.Errorf("NewClient().Timeout = %v, want 10s (the zero value means wait forever)", got)
	}
}

func TestPingHonoursContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := Ping(ctx, NewClient(), srv.URL)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Ping against a stuck server = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Ping took %v. The context allowed 50ms", elapsed.Round(time.Millisecond))
	}
}
