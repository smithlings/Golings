package notepages

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func post(h http.Handler, text string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(url.Values{"text": {text}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAddRedirectsWithFlash(t *testing.T) {
	h := NewApp("buy milk").Routes()
	rec := post(h, "  call Ada ")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/notes/2" {
		t.Fatalf("POST /notes: %d Location %q, want 303 to /notes/2", rec.Code, rec.Header().Get("Location"))
	}
	var flash *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "flash" {
			flash = c
		}
	}
	if flash == nil || flash.Value != "added" || !flash.HttpOnly {
		t.Errorf("flash cookie %v, want flash=added and HttpOnly", flash)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notes/2", nil))
	if want := "<h1>Note</h1><p>call Ada</p>"; rec.Body.String() != want {
		t.Errorf("GET /notes/2 = %q, want %q", rec.Body, want)
	}
}

func TestAddEmptyShowsError(t *testing.T) {
	h := NewApp("buy milk").Routes()
	rec := post(h, "   ")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("empty note: status %d, want 422", rec.Code)
	}
	want := `<ul><li>buy milk</li></ul><p class="error">write something first</p>`
	if rec.Body.String() != want {
		t.Errorf("empty note: body %q, want %q", rec.Body, want)
	}
	if len(rec.Result().Cookies()) != 0 || rec.Header().Get("Location") != "" {
		t.Errorf("empty note: got a cookie or a redirect, want neither")
	}
}

func TestListStillPlain(t *testing.T) {
	rec := httptest.NewRecorder()
	NewApp("buy milk").Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notes", nil))
	if want := "<ul><li>buy milk</li></ul>"; rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("GET /notes: %d %q, want 200 %q", rec.Code, rec.Body, want)
	}
}
