// A server on the internet meets clients that send half a request and stop,
// bodies that never end, and a database that hangs. Each of these needs a
// limit of its own, and each limit covers a different part of the time:
//
//	connect   headers   body   the handler works   answer
//	          |---------- WriteTimeout starts after the headers -->
//
// When WriteTimeout runs out, the handler is not told, and the client gets no
// answer at all. A limit that should end in a status code has to live in the
// handler.
//
// The code below was written by a colleague, who wanted no request to hang. It
// limits the size of the body, and WriteTimeout is there to stop a slow save.
// Neither does what the list below promises, and a client that never finishes
// its headers or its body was forgotten.
//
// Ask yourself: Which part of a request does each limit cover, and what does
// the client see when it runs out?
//
// Done when: NewServer(save) returns a server for POST /notes, where save is a
// SaveFunc and the body is one Note as JSON.
//   - It answers 201 once save has stored the note, and 500 when save fails.
//   - It answers 400 without calling save when the body is anything but one
//     note. ({} and null count as an empty note.)
//   - It answers 413 to a body of more than MaxBody bytes, spaces included,
//     and does not read the rest.
//   - It closes a connection whose headers take longer than 5 seconds.
//   - It waits 15 seconds for the whole body, counted from the start of the
//     request or from the end of the headers. After that it does not call
//     save, and the client may get a 400 or 408, or no answer.
//   - It gives save 8 seconds for itself. Then the ctx of save ends. If save
//     then returns an error, the client gets a 503, whatever that error says.
//     If save returns nil, the note is stored and the client gets the 201.
//   - It gives up writing an answer after a minute at most.
//   - A request that is slow in every part, but inside every limit, still
//     gets its answer.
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

		ctx, cancel := context.WithTimeout(r.Context(), saveTimeout)
		defer cancel()
		err = save(ctx, n)
		if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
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
