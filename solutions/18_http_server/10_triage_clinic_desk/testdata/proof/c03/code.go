package c03

import (
	"io"
	"net/http"
)

const maxPhoto = 2 << 20 // 2 MB

func (s *Server) Upload(w http.ResponseWriter, r *http.Request) {
	photo, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "could not read the photo", http.StatusBadRequest)
		return
	}
	if len(photo) > maxPhoto {
		http.Error(w, "the photo is larger than 2 MB", http.StatusRequestEntityTooLarge)
		return
	}
	if err := s.save(r.Context(), photo); err != nil {
		http.Error(w, "could not save the photo", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
