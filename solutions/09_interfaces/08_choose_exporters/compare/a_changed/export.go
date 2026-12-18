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

var formats = map[string]func(io.Writer, [][]string) error{
	"csv":  writeCSV,
	"tsv":  writeTSV,
	"json": writeJSON,
}

// Register adds a format. Like database/sql, it panics when the name is
// already taken, so a clash shows at start-up. Call it from init.
func Register(name string, write func(w io.Writer, rows [][]string) error) {
	if _, taken := formats[name]; taken {
		panic("export: format " + name + " registered twice")
	}
	formats[name] = write
}

// Write writes rows to w in the named format.
func Write(w io.Writer, format string, rows [][]string) error {
	write, ok := formats[format]
	if !ok {
		return fmt.Errorf("format %q: %w", format, ErrUnknownFormat)
	}
	return write(w, rows)
}

func writeCSV(w io.Writer, rows [][]string) error {
	cw := csv.NewWriter(w)
	if err := cw.WriteAll(rows); err != nil {
		return err
	}
	return cw.Error()
}

func writeTSV(w io.Writer, rows [][]string) error {
	for _, row := range rows {
		if _, err := io.WriteString(w, strings.Join(row, "\t")+"\n"); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(w io.Writer, rows [][]string) error {
	return json.NewEncoder(w).Encode(rows)
}
