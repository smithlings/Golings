package c10

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type store struct{ left []string }

func (s *store) LeaveChoir(_ context.Context, child string) error {
	s.left = append(s.left, child)
	return nil
}

type Site struct{ store *store }

func (*Site) codeFits(child, code string) bool { return child == "c-17" && code == "x9f2" }

func TestTheVirusCheckTakesTheChildOut(t *testing.T) {
	s := &Site{&store{}}
	mux := http.NewServeMux()
	s.Routes(mux)
	srv := httptest.NewServer(http.NewCrossOriginProtection().Handler(mux))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/choir/leave/c-17/x9f2") // no browser, no cookie, no click
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if len(s.store.left) != 1 || resp.StatusCode != 200 {
		t.Errorf("status %d %q, left: %v; want c-17 to be out", resp.StatusCode, body, s.store.left)
	}
}
