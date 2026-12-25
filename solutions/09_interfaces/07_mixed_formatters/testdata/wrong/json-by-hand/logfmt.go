// Wrong: builds the JSON with Sprintf, so a quote or newline breaks it.

package logfmt

import (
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
	return fmt.Sprintf(`{"time":"%s","level":"%s","msg":"%s"}`, e.Time.Format(time.RFC3339), e.Level, e.Msg), nil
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
