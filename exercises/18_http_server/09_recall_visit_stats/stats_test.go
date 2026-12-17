package visitstats

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestCountsUnderLoad(t *testing.T) {
	tests := []struct {
		name string
		hits map[string]int
	}{
		{"three pages", map[string]int{"/pricing": 120, "/docs": 80, "/": 40}},
		{"one page", map[string]int{"/health": 300}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewTracker()
			h := tr.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			var wg sync.WaitGroup
			for path, n := range tt.hits {
				for range n {
					wg.Go(func() {
						h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
					})
					wg.Go(func() {
						tr.Stats().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/stats", nil))
					})
				}
			}
			wg.Wait()

			rec := httptest.NewRecorder()
			tr.Stats().ServeHTTP(rec, httptest.NewRequest("GET", "/stats", nil))
			var got map[string]int
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("Stats body %q is not a JSON object of counts: %v", rec.Body.String(), err)
			}
			if !maps.Equal(got, tt.hits) {
				t.Errorf("Stats = %v, want %v after all requests finished", got, tt.hits)
			}
		})
	}
}

func TestPassesRequestOn(t *testing.T) {
	tr := NewTracker()
	h := tr.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/tea", nil))
	if rec.Code != http.StatusTeapot {
		t.Errorf("status = %d, want %d from the wrapped handler", rec.Code, http.StatusTeapot)
	}
}
