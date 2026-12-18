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

var encoders = map[string]Encoder{
	"csv":  csvEncoder{},
	"tsv":  tsvEncoder{},
	"json": jsonEncoder{},
}

// Write writes rows to w in the named format.
func Write(w io.Writer, format string, rows [][]string) error {
	enc, ok := encoders[format]
	if !ok {
		return fmt.Errorf("format %q: %w", format, ErrUnknownFormat)
	}
	return enc.Encode(w, rows)
}
