package c02

import (
	"log/slog"
	"net/http"
	"strconv"
)

func (s *Site) SavePoints(w http.ResponseWriter, r *http.Request) {
	test := r.PathValue("test")
	points := make(map[string]int)
	for _, pupil := range s.pupils(test) {
		n, _ := strconv.Atoi(r.PostFormValue("points-" + pupil))
		points[pupil] = n
	}
	if err := s.store.SavePoints(r.Context(), test, points); err != nil {
		slog.Error("save points", "test", test, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/tests/"+test, http.StatusSeeOther)
}
