package c03

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type Server struct{}

func (s *Server) save(context.Context, []byte) error { return nil }

// endless hands out zeros and counts them.
type endless struct{ read int }

func (e *endless) Read(p []byte) (int, error) {
	clear(p)
	e.read += len(p)
	return len(p), nil
}

func TestEverythingIsReadBeforeTheCheck(t *testing.T) {
	const sent = 20 * maxPhoto
	src := &endless{}
	w := httptest.NewRecorder()
	new(Server).Upload(w, httptest.NewRequest("POST", "/photos", io.LimitReader(src, sent)))
	if w.Code != http.StatusRequestEntityTooLarge || src.read != sent {
		t.Errorf("answered %d after reading %d bytes, want 413 after all %d", w.Code, src.read, sent)
	}
}
