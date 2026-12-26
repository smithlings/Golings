package c04

import (
	"encoding/json"
	"net/http"
)

func (s *Server) LabResult(w http.ResponseWriter, r *http.Request) {
	var res Result
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		http.Error(w, "want a result in JSON", http.StatusBadRequest)
		return
	}
	if err := s.save(r.Context(), res); err != nil {
		http.Error(w, "could not save the result", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
