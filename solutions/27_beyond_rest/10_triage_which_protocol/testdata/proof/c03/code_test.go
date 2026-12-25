package c03

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnswersCanBeKept(t *testing.T) {
	for _, now := range []string{`{"mon":"7-21"}`, `{"mon":"closed"}`} {
		text := []byte(now)
		hours.Store(&text) // as each copy does once a minute
		w := httptest.NewRecorder()
		Hours(w, httptest.NewRequest(http.MethodGet, "/hours", nil))
		if got := w.Body.String(); got != now {
			t.Errorf("got %s, want %s", got, now)
		}
		// 60 seconds in the copy, 240 in the proxy and 240 in the browser are less than 600.
		if got := w.Header().Get("Cache-Control"); got != "public, max-age=240" {
			t.Errorf("Cache-Control is %q", got)
		}
	}
}
