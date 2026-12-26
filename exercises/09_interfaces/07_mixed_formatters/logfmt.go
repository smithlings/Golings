// I AM NOT DONE

// Mixed: interfaces, io.Writer, JSON encoding and struct tags.
//
// A logger lets you choose how each entry is written by plugging in a
// Formatter. Two formats are needed:
//
//	text: 2026-03-04T18:30:00Z INFO user signed in
//	json: {"time":"2026-03-04T18:30:00Z","level":"INFO","msg":"user signed in"}
//
// Done when: TextFormatter and JSONFormatter satisfy Formatter and produce
// the two formats above (e.Time.Format(time.RFC3339) writes the time,
// and encoding/json builds the JSON), and Write writes every Entry to w
// through f, one per line, stopping at the first error.
package logfmt

import (
	"io"
	"time"
)

type Entry struct {
	Time  time.Time
	Level string
	Msg   string
}

type Formatter interface {
	Format(e Entry) (string, error)
}

func Write(w io.Writer, f Formatter, entries []Entry) error {
	return nil
}
