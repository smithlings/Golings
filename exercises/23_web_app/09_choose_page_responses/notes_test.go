package notepages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	NewApp("buy milk", "call Ada").Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestList(t *testing.T) {
	rec := get("/notes")
	if want := "<ul><li>buy milk</li><li>call Ada</li></ul>"; rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("GET /notes: %d %q, want 200 %q", rec.Code, rec.Body, want)
	}
}

func TestShow(t *testing.T) {
	rec := get("/notes/2")
	if want := "<h1>Note</h1><p>call Ada</p>"; rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("GET /notes/2: %d %q, want 200 %q", rec.Code, rec.Body, want)
	}
}

func TestMissing(t *testing.T) {
	for _, target := range []string{"/notes/9", "/notes/0", "/notes/two"} {
		rec := get(target)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404: the status is sent with the first write, so WriteHeader has to come before the page", target, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "There is no note "+target[len("/notes/"):]+".") {
			t.Errorf("GET %s: body %q, want the \"There is no note\" page", target, rec.Body)
		}
	}
}

func TestPagesAreHTML(t *testing.T) {
	for _, target := range []string{"/notes", "/notes/1", "/notes/9"} {
		if got := get(target).Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("GET %s: Content-Type %q, want text/html; charset=utf-8", target, got)
		}
	}
}
