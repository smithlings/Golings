package requestid

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

var echoID = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, IDFrom(r.Context()))
})

func TestRequestIDGenerated(t *testing.T) {
	rec := httptest.NewRecorder()
	RequestID(echoID).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	header := rec.Header().Get("X-Request-ID")
	if header == "" {
		t.Fatalf("no X-Request-ID response header")
	}
	if body := rec.Body.String(); body != header {
		t.Errorf("handler saw ID %q, response header says %q: pass r.WithContext(ctx) to next", body, header)
	}
}

func TestRequestIDReused(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "trace-7f3a")
	rec := httptest.NewRecorder()
	RequestID(echoID).ServeHTTP(rec, req)
	if body := rec.Body.String(); body != "trace-7f3a" {
		t.Errorf("handler saw ID %q, want the caller's trace-7f3a", body)
	}
}
