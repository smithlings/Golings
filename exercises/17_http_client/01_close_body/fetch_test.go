package fetch

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// countingTransport counts the response bodies it hands out and closes.
type countingTransport struct {
	opened, closed atomic.Int64
}

func (ct *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	ct.opened.Add(1)
	resp.Body = &countingBody{ReadCloser: resp.Body, closed: &ct.closed}
	return resp, nil
}

type countingBody struct {
	io.ReadCloser
	closed *atomic.Int64
}

func (b *countingBody) Close() error {
	b.closed.Add(1)
	return b.ReadCloser.Close()
}

func TestFetchClosesBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "pong")
	}))
	defer srv.Close()

	transport := &countingTransport{}
	client := &http.Client{Transport: transport}
	for range 3 {
		got, err := Fetch(client, srv.URL)
		if err != nil || got != "pong" {
			t.Fatalf("Fetch = %q, %v; want \"pong\", nil", got, err)
		}
	}
	if opened, closed := transport.opened.Load(), transport.closed.Load(); closed != opened {
		t.Errorf("%d response bodies opened, %d closed, want all closed", opened, closed)
	}
}

// failingBody returns some data and then an error, as a connection that
// drops mid-response would.
type failingBody struct {
	sent   bool
	closed *atomic.Int64
}

func (b *failingBody) Read(p []byte) (int, error) {
	if !b.sent {
		b.sent = true
		return copy(p, "po"), nil
	}
	return 0, errors.New("connection reset")
}

func (b *failingBody) Close() error {
	b.closed.Add(1)
	return nil
}

type failingTransport struct {
	opened, closed atomic.Int64
}

func (ft *failingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ft.opened.Add(1)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       &failingBody{closed: &ft.closed},
		Request:    req,
	}, nil
}

func TestFetchClosesBodyOnReadError(t *testing.T) {
	transport := &failingTransport{}
	client := &http.Client{Transport: transport}

	if _, err := Fetch(client, "http://example.invalid/"); err == nil {
		t.Fatal("Fetch returned nil error, want the read error")
	}
	if opened, closed := transport.opened.Load(), transport.closed.Load(); closed != opened {
		t.Errorf("%d response bodies opened, %d closed after a read error, want all closed", opened, closed)
	}
}
