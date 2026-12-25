package status

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

// The .invalid top-level domain never resolves, so a request that skips the
// test server's client fails instead of reaching a real host.
const baseURL = "http://status.invalid"

func TestHealthy(t *testing.T) {
	up := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/healthz" {
			http.NotFound(w, r)
		}
	}))
	if err := Healthy(t.Context(), up.Client(), baseURL); err != nil {
		t.Errorf("Healthy(up) = %v, want nil. The test server is reachable only through its own client", err)
	}

	down := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	if err := Healthy(t.Context(), down.Client(), baseURL); err == nil {
		t.Error("Healthy(down) = nil, want an error for status 503")
	}
}

func TestHealthyHonoursContext(t *testing.T) {
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Healthy(ctx, srv.Client(), baseURL); err == nil {
		t.Error("Healthy with a cancelled context returned nil, want an error")
	}
}

func TestHealthyCancelledWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cancel()
			select {
			case <-r.Context().Done():
			case <-time.After(time.Minute): // fake time inside synctest
			}
		}))
		start := time.Now()
		err := Healthy(ctx, srv.Client(), baseURL)
		if took := time.Since(start); err == nil || took != 0 {
			t.Errorf("Healthy = %v after %v when ctx is cancelled during the request, want an error at once", err, took)
		}
	})
}
