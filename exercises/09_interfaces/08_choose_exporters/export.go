// I AM NOT DONE

// A report page can be downloaded as CSV, as tab-separated text or as JSON.
// Write picks the format by name and writes the rows to any io.Writer. Rows
// come out wrong in one format: a tab-separated file must end every row
// with a newline, the last one too.
//
// Done when: Write writes the rows in the format "csv", "tsv" or "json",
// and returns an error that is ErrUnknownFormat for any other name.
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

// Write writes rows to w in the named format.
func Write(w io.Writer, format string, rows [][]string) error {
	switch format {
	case "csv":
		return writeCSV(w, rows)
	case "tsv":
		return writeTSV(w, rows)
	case "json":
		return json.NewEncoder(w).Encode(rows)
	}
	return fmt.Errorf("format %q: %w", format, ErrUnknownFormat)
}

func writeCSV(w io.Writer, rows [][]string) error {
	cw := csv.NewWriter(w)
	if err := cw.WriteAll(rows); err != nil {
		return err
	}
	return cw.Error()
}

func writeTSV(w io.Writer, rows [][]string) error {
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = strings.Join(row, "\t")
	}
	_, err := io.WriteString(w, strings.Join(lines, "\n"))
	return err
}
