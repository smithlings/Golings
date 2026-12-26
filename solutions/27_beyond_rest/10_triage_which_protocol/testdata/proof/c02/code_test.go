package c02

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

// street is a network on which each request takes 0.2 seconds.
type street struct{ requests int }

func (s *street) RoundTrip(r *http.Request) (*http.Response, error) {
	s.requests++
	time.Sleep(200 * time.Millisecond)
	w := httptest.NewRecorder()
	if r.URL.Path == "/works" {
		json.NewEncoder(w).Encode(make([]Work, 40))
	} else {
		json.NewEncoder(w).Encode(Artist{"Ada"})
	}
	return w.Result(), nil
}

func TestTakesEightSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &street{}
		start := time.Now()
		rows, err := (&App{&http.Client{Transport: s}}).FirstScreen(t.Context())
		if len(rows) != 40 || err != nil {
			t.Errorf("got %d rows and %v", len(rows), err)
		}
		if took := time.Since(start); s.requests != 41 || took != 8200*time.Millisecond {
			t.Errorf("%d requests in %v, want 41 in 8.2s", s.requests, took)
		}
	})
}
