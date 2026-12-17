package search

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	cases := []struct {
		url    string
		status int
		body   string
	}{
		{"/search?q=goroutines", 200, "searching \"goroutines\", first 10 results\n"},
		{"/search?q=generics&limit=3", 200, "searching \"generics\", first 3 results\n"},
		{"/search?limit=3", 400, ""},
		{"/search?q=maps&limit=lots", 400, ""},
		{"/search?q=maps&limit=0", 400, ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		Search(rec, httptest.NewRequest(http.MethodGet, c.url, nil))
		if rec.Code != c.status {
			t.Errorf("GET %s: status %d, want %d", c.url, rec.Code, c.status)
		}
		if c.status == 200 && rec.Body.String() != c.body {
			t.Errorf("GET %s: body %q, want %q", c.url, rec.Body.String(), c.body)
		}
		if c.status != 200 && strings.Contains(rec.Body.String(), "searching") {
			t.Errorf("GET %s: body %q still describes a search after the 400, want only the error", c.url, rec.Body.String())
		}
	}
}
