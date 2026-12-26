package c05

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTheContextEndsEveryWait(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			io.WriteString(w, `{"rain": true}`)
			return
		case "/half": // starts to answer, then hangs
			io.WriteString(w, `{"ra`)
			w.(http.Flusher).Flush()
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	if rain, err := RainSoon(t.Context(), srv.URL+"/ok"); !rain || err != nil {
		t.Fatalf("RainSoon = %v, %v", rain, err)
	}
	for _, path := range []string{"/silent", "/half"} {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		if _, err := RainSoon(ctx, srv.URL+path); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s: got %v, want the deadline", path, err)
		}
		cancel()
	}
}
