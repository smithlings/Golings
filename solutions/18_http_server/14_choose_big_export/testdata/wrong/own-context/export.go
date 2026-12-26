// Wrong: the visitor has left, and the export goes on reading.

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
		if err := write(&file, source.Bookings(context.Background(), year)); err != nil {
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
