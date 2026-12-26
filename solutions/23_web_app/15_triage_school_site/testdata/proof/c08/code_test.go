package c08

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type Site struct {
	mu    sync.Mutex
	users map[string]string
}

func (*Site) check(string, string) (string, bool)               { return "teacher", true }
func (*Site) draw(w http.ResponseWriter, name string, data any) {}

func (*Site) visitor(r *http.Request) string {
	c, err := r.Cookie("id")
	if err != nil {
		return ""
	}
	return c.Value
}

func TestTheOldIDIsSignedInToo(t *testing.T) {
	s := &Site{users: map[string]string{}}
	seen := &http.Cookie{Name: "id", Value: "7f3a91"} // the pupil wrote this down
	r := httptest.NewRequest("POST", "/signin", nil)
	r.AddCookie(seen)
	w := httptest.NewRecorder()
	s.SignIn(w, r)

	home := httptest.NewRequest("GET", "/", nil)
	home.AddCookie(seen)
	if got := s.users[s.visitor(home)]; got != "teacher" || len(w.Result().Cookies()) != 0 {
		t.Errorf("the pupil's browser is signed in as %q, want teacher", got)
	}
}
