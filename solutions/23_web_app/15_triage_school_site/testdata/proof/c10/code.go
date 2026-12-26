package c10

import (
	"fmt"
	"log/slog"
	"net/http"
)

func (s *Site) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /choir/leave/{child}/{code}", s.LeaveChoir)
}

func (s *Site) LeaveChoir(w http.ResponseWriter, r *http.Request) {
	child := r.PathValue("child")
	if !s.codeFits(child, r.PathValue("code")) {
		http.Error(w, "This link is not valid.", http.StatusNotFound)
		return
	}
	if err := s.store.LeaveChoir(r.Context(), child); err != nil {
		slog.Error("leave choir", "child", child, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "Your child is no longer in the choir.")
}
