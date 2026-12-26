package c03

import (
	"net/http"
	"strings"
)

func (s *Site) SignIn(w http.ResponseWriter, r *http.Request) {
	user, ok := s.check(r.PostFormValue("name"), r.PostFormValue("password"))
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		s.draw(w, "signin.html", "Wrong name or password.")
		return
	}
	s.begin(w, user)

	next := r.PostFormValue("next")
	if !strings.HasPrefix(next, "/") {
		next = "/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}
