package c09

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTheBodyIsCutOff(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "51.5,-0.1\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done() // the rest of a long file is still to come
	}))
	defer srv.Close()
	c := &Client{base: srv.URL, http: http.DefaultClient}
	f, err := c.Track(t.Context(), "t-5")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := io.ReadAll(f); !errors.Is(err, context.Canceled) {
		t.Errorf("reading the track: %v, want context canceled", err)
	}
}
