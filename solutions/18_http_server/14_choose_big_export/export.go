// A campsite takes some 3,000 bookings a year. The office downloads them once a
// month as a file for its spreadsheet, and the bookkeeping starts from that file.
// Last month the database went away in the middle of a download. The browser showed
// a finished file with 1,100 bookings, and nobody noticed for a week.
//
// The status of an answer goes out before its first byte. After that a handler can
// no longer call it a 500. What it can still do is panic with http.ErrAbortHandler:
// net/http then cuts the connection without a word in the log, and the browser
// reports that the download has failed.
//
// Done when: Export(source) answers GET /bookings/{year}, where the tests put it, with
//   - a CSV file: a line with the names of the columns, then one line per Booking, in
//     the order of the Source. Amounts look like 129.50, and none is below zero. A
//     name stays as it is, also with a comma, a quote or a line break in it, or an = in
//     front. The office imports names as text, so none of them runs as a formula. A year
//     without bookings gives only the first line.
//   - the Content-Type text/csv; charset=utf-8 and a Content-Disposition with a file
//     name such as bookings-2026.csv.
//   - 400 for a year that is not a number, without asking the Source.
//   - something that no browser takes for a finished file, if the Source fails, however
//     late: a status of 500, or a connection that breaks off.
//
// When the visitor leaves, the Source hears of it through its ctx.
package bigexport

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"strconv"
)

// Booking is one stay.
type Booking struct {
	Site    string // the name of the campsite
	Guest   string
	Arrival string // such as 2026-07-04
	Nights  int
	Cents   int
}

// Source reads bookings from the database, row by row. After an error it ends.
type Source interface {
	Bookings(ctx context.Context, year int) iter.Seq2[Booking, error]
}

// Export returns a handler that sends the bookings of a year as a file.
func Export(source Source) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		year, err := strconv.Atoi(r.PathValue("year"))
		if err != nil {
			http.Error(w, "the year must be a number", http.StatusBadRequest)
			return
		}
		var file bytes.Buffer
		if err := write(&file, source.Bookings(r.Context(), year)); err != nil {
			slog.Error("export bookings", "year", year, "error", err)
			http.Error(w, "The export did not work. Please try again.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=bookings-%d.csv", year))
		w.Header().Set("Content-Length", strconv.Itoa(file.Len()))
		file.WriteTo(w) // it fails only when the visitor has gone
	})
}

// write writes the bookings to w as CSV.
func write(w io.Writer, bookings iter.Seq2[Booking, error]) error {
	out := csv.NewWriter(w)
	out.Write([]string{"guest", "arrival", "nights", "amount"}) // Error below reports it
	for b, err := range bookings {
		if err != nil {
			return err
		}
		amount := fmt.Sprintf("%d.%02d", b.Cents/100, b.Cents%100)
		if err := out.Write([]string{b.Guest, b.Arrival, strconv.Itoa(b.Nights), amount}); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}
