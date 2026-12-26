package c01

import (
	"log/slog"
	"net/http"
)

func (s *Site) JoinClub(w http.ResponseWriter, r *http.Request) {
	club, child := r.PathValue("club"), s.childOf(r)
	_, err := s.db.ExecContext(r.Context(), `
		INSERT INTO members (club, child)
		SELECT ?, ? WHERE (SELECT count(*) FROM members WHERE club = ?) < 20
		ON CONFLICT DO NOTHING`, club, child, club)
	var in bool
	if err == nil {
		err = s.db.QueryRowContext(r.Context(),
			`SELECT EXISTS (SELECT 1 FROM members WHERE club = ? AND child = ?)`, club, child).Scan(&in)
	}
	if err != nil {
		slog.Error("join club", "club", club, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	if !in {
		http.Error(w, "This club is full.", http.StatusConflict)
		return
	}
	http.Redirect(w, r, "/clubs/"+club, http.StatusSeeOther)
}
