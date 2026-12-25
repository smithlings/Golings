package c10

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// ask calls Waves ten times, with the client that the text describes, and counts
// the connections that the service sees.
func ask(t *testing.T, status int, text string) (opened int64, last error) {
	var conns atomic.Int64
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, text)
	}))
	s.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	s.Start()
	t.Cleanup(s.Close)
	c := &Client{url: s.URL, http: &http.Client{}}
	for range 10 {
		_, last = c.Waves(t.Context(), "oban")
	}
	return conns.Load(), last
}

func TestEachCallAtNightKeepsAConnection(t *testing.T) {
	if opened, err := ask(t, 503, "closed until six"); opened != 10 || err == nil {
		t.Errorf("at night: %d connections for 10 calls, %v, want 10 and an error", opened, err)
	}
	if _, err := ask(t, 200, `{"metres": 1.5}`); err != nil {
		t.Errorf("by day: %v", err)
	}
}

type body struct {
	io.ReadCloser
	closed *int
}

func (b body) Close() error {
	*b.closed++
	return b.ReadCloser.Close()
}

type counting struct{ closed *int }

func (c counting) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		resp.Body = body{resp.Body, c.closed}
	}
	return resp, err
}

func TestOnlyTheBodyOfTheDayIsClosed(t *testing.T) {
	for status, want := range map[int]int{200: 1, 503: 0} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			fmt.Fprint(w, `{"metres": 1.5}`)
		}))
		closed := 0
		c := &Client{url: s.URL, http: &http.Client{Transport: counting{&closed}}}
		c.Waves(t.Context(), "oban")
		if closed != want {
			t.Errorf("status %d: closed %d times, want %d", status, closed, want)
		}
		s.CloseClientConnections()
		s.Close()
	}
}
