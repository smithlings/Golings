package courses

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	cases := []struct {
		body   string
		status int
	}{
		{`{"id":"go101","title":"Go from zero"}`, http.StatusCreated},
		{`{"title":"no id"}`, http.StatusBadRequest},
		{`not json`, http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		Create(rec, httptest.NewRequest(http.MethodPost, "/courses", strings.NewReader(c.body)))
		if rec.Code != c.status {
			t.Errorf("POST %s: status %d, want %d", c.body, rec.Code, c.status)
		}
		if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("POST %s: Content-Type %q, want application/json: set headers before WriteHeader", c.body, ct)
		}
	}
}
