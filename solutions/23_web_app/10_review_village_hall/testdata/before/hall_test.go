package hall

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func newSite() http.Handler {
	return NewApp(func() time.Time { return time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC) }).Routes()
}

// send posts a form, or gets the page if form is nil.
func send(site http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if form != nil {
		r = httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	w := httptest.NewRecorder()
	site.ServeHTTP(w, r)
	return w
}

func TestBook(t *testing.T) {
	site := newSite()
	if w := send(site, "/book", url.Values{"day": {"2026-05-04"}, "name": {"Ana"}}); w.Code != 303 {
		t.Fatalf("status %d, want 303", w.Code)
	}
	if w := send(site, "/book", url.Values{"day": {"2026-05-04"}, "name": {"Tom"}}); w.Code != 409 {
		t.Errorf("a taken day: status %d, want 409", w.Code)
	}
	if w := send(site, "/", nil); !strings.Contains(w.Body.String(), "2026-05-04: Ana") {
		t.Errorf("page:\n%s", w.Body)
	}
}
