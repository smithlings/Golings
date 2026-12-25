package c04

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type Result struct {
	Sample string `json:"sample"`
	Value  int    `json:"value"`
}

type Server struct{ saved []Result }

func (s *Server) save(_ context.Context, r Result) error {
	s.saved = append(s.saved, r)
	return nil
}

func TestTheServerClosesTheBody(t *testing.T) {
	s := &Server{}
	var last io.Reader
	conns := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if last != nil {
			if _, err := last.Read(make([]byte, 1)); !errors.Is(err, http.ErrBodyReadAfterClose) {
				t.Errorf("the body before this one: %v, want it closed", err)
			}
		}
		last = r.Body
		conns[r.RemoteAddr] = true
		s.LabResult(w, r)
	}))
	defer srv.Close()
	for _, body := range []string{`{"sample": "a1", "value": 7}`, `not JSON`, `{"sample": "a2", "value": 9}`} {
		resp, err := http.Post(srv.URL, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	if len(s.saved) != 2 || len(conns) != 1 {
		t.Errorf("saved %v over %d connections, want 2 results over 1", s.saved, len(conns))
	}
}
