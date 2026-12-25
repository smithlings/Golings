package c08

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Departure struct {
	Ferry       string `json:"ferry"`
	Leaves      string `json:"leaves"`
	MinutesLate int    `json:"minutes_late"`
}

func (s *Server) departures(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.today()); err != nil {
		slog.Error("departures", "err", err)
	}
}

type Server struct {
	today func() []Departure
}
