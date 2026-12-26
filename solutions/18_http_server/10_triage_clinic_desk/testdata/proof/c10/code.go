package c10

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

func (s *Server) Cancel(w http.ResponseWriter, r *http.Request) {
	visit, err := s.diary.Remove(r.PathValue("id"))
	if err != nil {
		http.Error(w, "no such visit", http.StatusNotFound)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
	defer cancel()
	go func() {
		if err := s.mail.Cancelled(ctx, visit); err != nil {
			slog.Error("mail not sent", "visit", visit.ID, "error", err)
		}
	}()
	w.WriteHeader(http.StatusNoContent)
}
