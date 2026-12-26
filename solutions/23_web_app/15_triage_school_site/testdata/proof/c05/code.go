package c05

import (
	"log/slog"
	"net/http"
	"time"
)

func (s *Site) Front(w http.ResponseWriter, r *http.Request) {
	page, err := s.frontPage(r)
	if err != nil {
		slog.Error("front page", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	w.Write(page)
}

func (s *Site) frontPage(r *http.Request) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.drawn) > time.Minute {
		page, err := s.render("front.html", r)
		if err != nil {
			return nil, err
		}
		s.front, s.drawn = page, time.Now()
	}
	return s.front, nil
}
