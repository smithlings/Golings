// Wrong: answers 503 in time and leaves save running.

package limits

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// MaxBody is the most bytes a note may take, as JSON.
const MaxBody = 64 << 10

// Note is what a client sends.
type Note struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// SaveFunc stores a note. It stops and returns an error when ctx ends.
type SaveFunc func(ctx context.Context, n Note) error

// NewServer returns a server that stores notes with save.
func NewServer(save SaveFunc) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("POST /notes", createNote(save))
	return &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		// Covers the body, save and the answer, so it has to be longer than
		// the first two together. It is the last resort: it sends no status.
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}
}

const saveTimeout = 8 * time.Second

func createNote(save SaveFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "the note is too long", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "cannot read the note", http.StatusBadRequest)
			return
		}
		var n Note
		if err := json.Unmarshal(body, &n); err != nil {
			http.Error(w, "not a JSON note", http.StatusBadRequest)
			return
		}

		saved := make(chan error, 1)
		go func() { saved <- save(context.WithoutCancel(r.Context()), n) }()
		select {
		case err = <-saved:
		case <-time.After(saveTimeout):
			http.Error(w, "storing the note took too long", http.StatusServiceUnavailable)
			return
		}
		if err != nil {
			http.Error(w, "cannot store the note", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
