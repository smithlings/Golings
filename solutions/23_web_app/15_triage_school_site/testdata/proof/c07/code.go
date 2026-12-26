package c07

import (
	"log/slog"
	"net/http"
)

func (s *Site) SavePhotos(w http.ResponseWriter, r *http.Request) {
	allowed := r.PostFormValue("photos") == "yes"
	if err := s.store.SetPhotos(r.Context(), s.childOf(r), allowed); err != nil {
		slog.Error("save photos", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/child", http.StatusSeeOther)
}
