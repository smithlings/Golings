package c07

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type store struct{ allowed bool }

func (s *store) SetPhotos(_ context.Context, _ string, allowed bool) error {
	s.allowed = allowed
	return nil
}

type Site struct{ store *store }

func (*Site) childOf(*http.Request) string { return "c-17" }

func TestAnEmptyBoxIsANo(t *testing.T) {
	for body, want := range map[string]bool{"photos=yes": true, "": false} {
		s := &Site{&store{allowed: !want}}
		r := httptest.NewRequest("POST", "/child/photos", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		s.SavePhotos(w, r)
		if s.store.allowed != want || w.Code != http.StatusSeeOther {
			t.Errorf("the form %q stores %v with status %d, want %v", body, s.store.allowed, w.Code, want)
		}
	}
}
