package store

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCRUD(t *testing.T) {
	api := NewStore().Routes()
	steps := []struct {
		method, path, body string
		status             int
	}{
		{"POST", "/courses", `{"id":"go101","title":"Go from zero","hours":6}`, 201},
		{"POST", "/courses", `{"id":"go101","title":"again"}`, 409},
		{"GET", "/courses/go101", "", 200},
		{"PUT", "/courses/go101", `{"title":"Go from zero, 2nd ed.","hours":8}`, 200},
		{"PUT", "/courses/rust101", `{"title":"wrong shop"}`, 404},
		{"DELETE", "/courses/go101", "", 204},
		{"GET", "/courses/go101", "", 404},
	}
	for _, s := range steps {
		if rec := do(api, s.method, s.path, s.body); rec.Code != s.status {
			t.Errorf("%s %s: status %d, want %d (%s)", s.method, s.path, rec.Code, s.status, strings.TrimSpace(rec.Body.String()))
		}
	}
}

func TestConcurrentRequests(t *testing.T) {
	api := NewStore().Routes()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			body := fmt.Sprintf(`{"id":"c%02d","title":"course %d"}`, i, i)
			do(api, "POST", "/courses", body)
			do(api, "GET", "/courses", "")
		})
	}
	wg.Wait()
	rec := do(api, "GET", "/courses", "")
	if n := strings.Count(rec.Body.String(), `"id"`); n != 20 {
		t.Errorf("listed %d courses after 20 concurrent creates, want 20", n)
	}
}
