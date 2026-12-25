package c06

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type body struct {
	io.ReadCloser
	open *int
}

func (b body) Close() error {
	*b.open--
	return b.ReadCloser.Close()
}

type watched struct{ open int }

func (w *watched) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		w.open++
		resp.Body = body{resp.Body, &w.open}
	}
	return resp, err
}

func TestTheCallerReadsAndCloses(t *testing.T) {
	pdf := strings.Repeat("page ", 1<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contracts/h-81" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, pdf)
	}))
	defer srv.Close()
	w := &watched{}
	c := &Client{base: srv.URL, http: &http.Client{Transport: w, Timeout: time.Minute}}

	f, err := c.Contract(t.Context(), "h-81")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(f); err != nil || string(got) != pdf {
		t.Errorf("read %d bytes, %v, want %d", len(got), err, len(pdf))
	}
	f.Close()
	if _, err := c.Contract(t.Context(), "h-82"); err == nil {
		t.Error("no error for a 404")
	}
	if w.open != 0 {
		t.Errorf("%d bodies are still open", w.open)
	}
}
