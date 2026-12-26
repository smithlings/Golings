package routes

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	cases := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/courses/go101", 200, "course go101\n"},
		{"GET", "/courses/go101/lessons/3", 200, "course go101, lesson 3\n"},
		{"POST", "/courses/go101", 405, ""},
		{"GET", "/courses/", 404, ""},
		{"GET", "/courses/go101/syllabus", 404, ""},
	}
	mux := NewMux()
	for _, c := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != c.status {
			t.Errorf("%s %s: status %d, want %d", c.method, c.path, rec.Code, c.status)
		}
		if c.body != "" && rec.Body.String() != c.body {
			t.Errorf("%s %s: body %q, want %q", c.method, c.path, rec.Body.String(), c.body)
		}
	}
}
