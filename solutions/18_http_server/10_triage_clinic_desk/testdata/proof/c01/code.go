package c01

import (
	"log/slog"
	"net/http"
)

func (s *Server) Book(w http.ResponseWriter, r *http.Request) {
	visit, err := s.diary.Add(r.FormValue("patient"), r.FormValue("slot"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	go func() {
		if err := s.mail.Booked(r.Context(), visit); err != nil {
			slog.Error("mail not sent", "visit", visit.ID, "error", err)
		}
	}()
	w.WriteHeader(http.StatusCreated)
}
