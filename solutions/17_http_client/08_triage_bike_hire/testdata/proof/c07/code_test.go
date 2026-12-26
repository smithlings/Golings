package c07

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMaintenanceLooksLikeAnEmptyStation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		io.WriteString(w, `{"error": "maintenance until 6:00"}`)
	}))
	defer srv.Close()
	c := &Client{base: srv.URL}
	if free, err := c.FreeBikes(t.Context(), "7"); free != 0 || err != nil {
		t.Errorf("FreeBikes = %d, %v, want 0 and no error", free, err)
	}
}
