package c04

import (
	"errors"
	"log/slog"
	"net/http"
)

func (s *Site) Search(w http.ResponseWriter, r *http.Request) {
	words := r.URL.Query().Get("q")
	rows, err := s.db.QueryContext(r.Context(),
		`SELECT title FROM news WHERE title LIKE ? ORDER BY day DESC LIMIT 20`, "%"+words+"%")
	if err != nil {
		slog.Error("search", "words", words, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	page := Results{Words: words}
	for rows.Next() {
		var title string
		if err = rows.Scan(&title); err != nil {
			break
		}
		page.Titles = append(page.Titles, title)
	}
	if err := errors.Join(err, rows.Err()); err != nil {
		slog.Error("search", "words", words, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	s.draw(w, "search.html", page)
}
