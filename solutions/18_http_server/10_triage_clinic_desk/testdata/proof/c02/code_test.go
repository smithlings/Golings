package c02

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Run with -race as well: many readers and no writer.
func TestManyRequestsAtOnce(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /fees/{treatment}", Fee)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", "/fees/vaccination", nil))
			if w.Body.String() != "25.50\n" {
				t.Errorf("got %q", w.Body)
			}
			w = httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", "/fees/massage", nil))
			if w.Code != http.StatusNotFound {
				t.Errorf("got %d for an unknown treatment", w.Code)
			}
		})
	}
	wg.Wait()
}
