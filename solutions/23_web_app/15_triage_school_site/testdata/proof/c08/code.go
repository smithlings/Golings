package c08

import (
	"net/http"
)

func (s *Site) SignIn(w http.ResponseWriter, r *http.Request) {
	user, ok := s.check(r.PostFormValue("name"), r.PostFormValue("password"))
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		s.draw(w, "signin.html", "Wrong name or password.")
		return
	}
	id := s.visitor(r)
	s.mu.Lock()
	s.users[id] = user
	s.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
