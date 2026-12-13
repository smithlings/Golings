// I AM NOT DONE

// Mixed: interfaces, io.Writer, JSON encoding and struct tags.
//
// A logger lets you choose how each entry is written by plugging in a
// Formatter. Two formats are needed:
//
//	text: 2026-03-04T18:30:00Z INFO user signed in
//	json: {"time":"2026-03-04T18:30:00Z","level":"INFO","msg":"user signed in"}
//
// TODO:
//  1. Write TextFormatter and JSONFormatter types that satisfy Formatter.
//     Format times with time.RFC3339, and build the JSON with
//     encoding/json instead of by hand.
//  2. Implement Write: format every entry with f and write it to w, one per
//     line. Stop at the first error.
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
