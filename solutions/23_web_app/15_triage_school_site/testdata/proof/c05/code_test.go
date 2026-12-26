package c05

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type Site struct {
	mu     sync.Mutex
	front  []byte
	drawn  time.Time
	layout func(r *http.Request) string
}

func (s *Site) render(_ string, r *http.Request) ([]byte, error) {
	return []byte(s.layout(r) + "Lunch: soup"), nil
}

func TestTheLayoutDecides(t *testing.T) {
	neutral := func(*http.Request) string { return "Hill School. " }
	greets := func(r *http.Request) string {
		if name := r.Header.Get("User"); name != "" {
			return "Hello, " + name + ". "
		}
		return "Hill School. "
	}
	for _, tt := range []struct {
		layout func(*http.Request) string
		want   string // what a visitor who is not signed in gets after Ms Berg
	}{
		{neutral, "Hill School. Lunch: soup"},
		{greets, "Hello, Ms Berg. Lunch: soup"},
	} {
		s := &Site{layout: tt.layout}
		signedIn := httptest.NewRequest("GET", "/", nil)
		signedIn.Header.Set("User", "Ms Berg")
		s.Front(httptest.NewRecorder(), signedIn)
		w := httptest.NewRecorder()
		s.Front(w, httptest.NewRequest("GET", "/", nil))
		if got := w.Body.String(); got != tt.want {
			t.Errorf("the next visitor gets %q, want %q", got, tt.want)
		}
	}
}
