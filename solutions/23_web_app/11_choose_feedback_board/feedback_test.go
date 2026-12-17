package feedback

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)

func list(h http.Handler) string {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/feedback", nil))
	return rec.Body.String()
}

func post(h http.Handler, text string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/feedback", strings.NewReader(url.Values{"text": {text}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestListShowsStoredMessages(t *testing.T) {
	s := NewStore()
	s.Add("love it", t0.Add(-90*time.Minute))
	h := NewApp(s, func() time.Time { return t0 })
	if got, want := list(h), "<ul><li>love it (2026-03-01 08:30)</li></ul>"; got != want {
		t.Errorf("GET /feedback = %q, want %q", got, want)
	}
}

func TestPostUsesTheClock(t *testing.T) {
	h := NewApp(NewStore(), func() time.Time { return t0 })
	rec := post(h, " ship it ")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/feedback" {
		t.Errorf("POST /feedback: %d Location %q, want 303 to /feedback", rec.Code, rec.Header().Get("Location"))
	}
	if got, want := list(h), "<ul><li>ship it (2026-03-01 10:00)</li></ul>"; got != want {
		t.Errorf("GET /feedback = %q, want %q: the time must come from the clock passed to NewApp, not from time.Now", got, want)
	}
}

func TestEmptyIsIgnored(t *testing.T) {
	s := NewStore()
	post(NewApp(s, func() time.Time { return t0 }), "   ")
	if got := s.All(); len(got) != 0 {
		t.Errorf("store holds %v after an empty post, want nothing", got)
	}
}
