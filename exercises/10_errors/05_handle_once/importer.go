// I AM NOT DONE

// Handle each error once. Either return it with context, because you
// cannot fix it here, or deal with it by logging and stopping, falling back
// or retrying.
//
// A common mistake is to log and return. Every layer then logs the same
// failure on its way up, and the log shows one problem five times with less
// context each time. Lower layers return. The top of the program (main, an
// HTTP handler, a job runner) is the one place that logs.
//
//	if err != nil {
//		log.Printf("charge failed: %v", err) // logged here, and again above
//		return err
//	}
//
// Done when:
//
//   - For a bad row, Import on an Importer returns an error that starts with
//     "line 2: sku B-2: " and still wraps the strconv cause.
//   - Import and parseRow log nothing.
//   - Run logs the failure exactly once, with the full context, and returns
//     exit code 1.
package importer

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

type Row struct {
	SKU string
	Qty int
}

type Importer struct {
	Log *slog.Logger
}

func (im *Importer) parseRow(line string) (Row, error) {
	sku, rawQty, _ := strings.Cut(line, ",")
	qty, err := strconv.Atoi(rawQty)
	if err != nil {
		im.Log.Error("bad quantity", "line", line, "err", err)
		return Row{}, fmt.Errorf("sku %s: %w", sku, err)
	}
	return Row{SKU: sku, Qty: qty}, nil
}

func (im *Importer) Import(lines []string) ([]Row, error) {
	var rows []Row
	for _, line := range lines {
		row, err := im.parseRow(line)
		if err != nil {
			im.Log.Error("import failed", "err", err)
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// Run is the top of the program, so it is where the error is logged. It
// returns a process exit code.
func (im *Importer) Run(lines []string) int {
	rows, err := im.Import(lines)
	if err != nil {
		im.Log.Error("import failed", "err", err)
		return 1
	}
	im.Log.Info("imported", "rows", len(rows))
	return 0
}
