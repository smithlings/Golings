package c08

import (
	"encoding/json"
	"net/http"
)

func (s *Server) Waiting(w http.ResponseWriter, r *http.Request) {
	perRoom := map[string]int{}
	for _, p := range s.Patients() {
		perRoom[p.Room]++
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(perRoom)
}
