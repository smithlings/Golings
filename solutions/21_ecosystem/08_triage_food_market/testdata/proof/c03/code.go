package c03

import (
	"fmt"
	"log/slog"
	"net/http"

	"golang.org/x/time/rate"
)

func (m *Market) CheckStreet(w http.ResponseWriter, r *http.Request) {
	limiter := rate.NewLimiter(10, 1) // ten a second, one at a time
	if err := limiter.Wait(r.Context()); err != nil {
		http.Error(w, "Please try again.", http.StatusServiceUnavailable)
		return
	}
	known, err := m.streets.Known(r.Context(), r.FormValue("street"))
	if err != nil {
		slog.Error("check street", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, known)
}
