package c01

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type Visit struct{ ID string }

type diary struct{}

func (diary) Add(patient, slot string) (Visit, error) { return Visit{patient + "@" + slot}, nil }

// mailer is a slow mail server: only the end of ctx ends the call.
type mailer struct{ result chan error }

func (m *mailer) Booked(ctx context.Context, _ Visit) error {
	<-ctx.Done()
	m.result <- ctx.Err()
	return ctx.Err()
}

type Server struct {
	diary diary
	mail  *mailer
}

func TestTheMailStopsWithTheRequest(t *testing.T) {
	s := &Server{mail: &mailer{result: make(chan error, 1)}}
	srv := httptest.NewServer(http.HandlerFunc(s.Book))
	defer srv.Close()
	resp, err := http.Post(srv.URL, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	// The client is still connected. Returning from the handler is enough.
	if err := <-s.mail.result; resp.StatusCode != 201 || !errors.Is(err, context.Canceled) {
		t.Errorf("status %d, mail ended with %v, want context canceled", resp.StatusCode, err)
	}
}
