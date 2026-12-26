package feedback

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)

func newApp() (http.Handler, *bytes.Buffer) {
	s := NewStore()
	s.Add("older", t0.Add(-5*time.Minute))
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	return NewApp(s, func() time.Time { return t0 }, log), &logs
}

func do(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestListShowsAge(t *testing.T) {
	h, logs := newApp()
	rec := do(h, http.MethodGet, "/feedback", "")
	if want := "<ul><li>older (2026-03-01 09:55, 5 min ago)</li></ul>"; rec.Body.String() != want {
		t.Errorf("GET /feedback = %q, want %q", rec.Body, want)
	}
	if !strings.Contains(logs.String(), `msg="feedback listed"`) {
		t.Errorf("log %q has no \"feedback listed\" line", logs)
	}
}

func TestAddIsLogged(t *testing.T) {
	h, logs := newApp()
	rec := do(h, http.MethodPost, "/feedback", url.Values{"text": {"new"}}.Encode())
	if rec.Code != http.StatusSeeOther {
		t.Errorf("POST /feedback: %d, want 303", rec.Code)
	}
	if !strings.Contains(logs.String(), `msg="feedback added" n=2`) {
		t.Errorf("log %q has no \"feedback added\" line with n=2", logs)
	}
}

func TestCount(t *testing.T) {
	h, logs := newApp()
	do(h, http.MethodPost, "/feedback", url.Values{"text": {"new"}}.Encode())
	rec := do(h, http.MethodGet, "/feedback/count", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "2" {
		t.Errorf("GET /feedback/count: %d %q, want 200 \"2\"", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type %q, want text/plain; charset=utf-8", got)
	}
	if !strings.Contains(logs.String(), `msg="feedback counted" n=2`) {
		t.Errorf("log %q has no \"feedback counted\" line with n=2", logs)
	}
}
