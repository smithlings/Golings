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
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type Entry struct {
	Time  time.Time `json:"time"`
	Level string    `json:"level"`
	Msg   string    `json:"msg"`
}

type Formatter interface {
	Format(e Entry) (string, error)
}

type TextFormatter struct{}

func (TextFormatter) Format(e Entry) (string, error) {
	return fmt.Sprintf("%s %s %s", e.Time.Format(time.RFC3339), e.Level, e.Msg), nil
}

type JSONFormatter struct{}

func (JSONFormatter) Format(e Entry) (string, error) {
	data, err := json.Marshal(e)
	return string(data), err
}

func Write(w io.Writer, f Formatter, entries []Entry) error {
	for _, e := range entries {
		line, err := f.Format(e)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
