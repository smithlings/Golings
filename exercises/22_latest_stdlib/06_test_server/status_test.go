package status

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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
		t.Errorf("Healthy(up) = %v, want nil. Send the request with the client you were given", err)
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
		t.Error("Healthy with a cancelled context returned nil. Build the request with http.NewRequestWithContext")
	}
}
