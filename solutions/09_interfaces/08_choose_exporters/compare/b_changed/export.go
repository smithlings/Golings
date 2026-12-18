package export

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ErrUnknownFormat is returned for a format name Write does not know.
var ErrUnknownFormat = errors.New("unknown format")

// Encoder writes rows in one format.
type Encoder interface {
	Encode(w io.Writer, rows [][]string) error
}

type csvEncoder struct{}

func (csvEncoder) Encode(w io.Writer, rows [][]string) error {
	cw := csv.NewWriter(w)
	if err := cw.WriteAll(rows); err != nil {
		return err
	}
	return cw.Error()
}

type tsvEncoder struct{}

func (tsvEncoder) Encode(w io.Writer, rows [][]string) error {
	for _, row := range rows {
		if _, err := io.WriteString(w, strings.Join(row, "\t")+"\n"); err != nil {
			return err
		}
	}
	return nil
}

type jsonEncoder struct{}

func (jsonEncoder) Encode(w io.Writer, rows [][]string) error {
	return json.NewEncoder(w).Encode(rows)
}

// EncoderFunc lets a plain function be an Encoder.
type EncoderFunc func(w io.Writer, rows [][]string) error

// Encode calls f.
func (f EncoderFunc) Encode(w io.Writer, rows [][]string) error { return f(w, rows) }

var encoders = map[string]Encoder{
	"csv":  csvEncoder{},
	"tsv":  tsvEncoder{},
	"json": jsonEncoder{},
}

// Register adds a format. Like database/sql, it panics when the name is
// already taken, so a clash shows at start-up. Call it from init.
func Register(name string, write func(w io.Writer, rows [][]string) error) {
	if _, taken := encoders[name]; taken {
		panic("export: format " + name + " registered twice")
	}
	encoders[name] = EncoderFunc(write)
}

// Write writes rows to w in the named format.
func Write(w io.Writer, format string, rows [][]string) error {
	enc, ok := encoders[format]
	if !ok {
		return fmt.Errorf("format %q: %w", format, ErrUnknownFormat)
	}
	return enc.Encode(w, rows)
}
