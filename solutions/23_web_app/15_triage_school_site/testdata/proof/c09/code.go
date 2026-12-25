package c09

import (
	"bytes"
	"log/slog"
	"net/http"
)

func (s *Site) Timetable(w http.ResponseWriter, r *http.Request) {
	class := r.PathValue("class")
	lessons, err := s.store.Lessons(r.Context(), class)
	if err != nil {
		s.failed(w, "timetable", err)
		return
	}
	var page bytes.Buffer
	if err := s.pages.ExecuteTemplate(&page, "timetable.html", lessons); err != nil {
		s.failed(w, "timetable", err)
		return
	}
	page.WriteTo(w)
}

func (s *Site) failed(w http.ResponseWriter, page string, err error) {
	slog.Error("page failed", "page", page, "error", err)
	http.Error(w, "Please try again.", http.StatusInternalServerError)
}
