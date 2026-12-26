package c08

import (
	"net/http/httptest"
	"testing"
)

type Patient struct{ Room string }

type Server struct{}

func (s *Server) Patients() []Patient {
	return []Patient{{"x-ray"}, {"blood"}, {"dr-hill"}, {"x-ray"}, {"eyes"}, {"ward"}}
}

func TestTheTextIsTheSameEveryTime(t *testing.T) {
	const want = `{"blood":1,"dr-hill":1,"eyes":1,"ward":1,"x-ray":2}` + "\n"
	for range 100 {
		w := httptest.NewRecorder()
		new(Server).Waiting(w, httptest.NewRequest("GET", "/waiting", nil))
		if w.Body.String() != want {
			t.Fatalf("got %s", w.Body)
		}
	}
}
