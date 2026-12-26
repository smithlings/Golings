package c08

import (
	"log/slog"
	"net/http"
)

func (m *Market) Search(w http.ResponseWriter, r *http.Request) {
	if !m.searches.Allow() {
		http.Error(w, "Many people are searching. Please try again.", http.StatusTooManyRequests)
		return
	}
	offers, err := m.find(r.Context(), r.FormValue("q"))
	if err != nil {
		slog.Error("search", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	m.draw(w, "offers.html", offers)
}
