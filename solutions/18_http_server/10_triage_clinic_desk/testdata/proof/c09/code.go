package c09

import "net/http"

func (s *Server) Reserve(w http.ResponseWriter, r *http.Request) {
	slot, patient := r.PathValue("slot"), r.FormValue("patient")
	if !s.diary.Free(slot) {
		http.Error(w, "that time is taken", http.StatusConflict)
		return
	}
	if err := s.insurer.Covers(r.Context(), patient); err != nil {
		http.Error(w, "please call the desk", http.StatusUnprocessableEntity)
		return
	}
	s.diary.Put(slot, patient)
	w.WriteHeader(http.StatusCreated)
}
