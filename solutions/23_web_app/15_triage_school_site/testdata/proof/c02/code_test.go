package c02

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type store struct{ points map[string]int }

func (s *store) SavePoints(_ context.Context, _ string, points map[string]int) error {
	s.points = points
	return nil
}

type Site struct{ store *store }

func (s *Site) pupils(string) []string { return []string{"ada", "bo"} }

func TestTheIllPupilGetsZero(t *testing.T) {
	s := &Site{&store{}}
	form := url.Values{"points-ada": {"18"}, "points-bo": {""}}
	r := httptest.NewRequest("POST", "/tests/7", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.SavePoints(w, r)
	n, saved := s.store.points["bo"]
	if w.Code != http.StatusSeeOther || !saved || n != 0 || s.store.points["ada"] != 18 {
		t.Errorf("status %d, saved %v; want bo with 0 points", w.Code, s.store.points)
	}
}
