// Wrong: Write ignores the errors of the formatter and the writer.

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
		line, _ := f.Format(e)
		fmt.Fprintln(w, line)
	}
	return nil
}
