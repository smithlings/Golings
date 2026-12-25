package bigexport

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	os.Exit(m.Run())
}

// rows is a Source with n bookings. Then it fails with err, if there is one.
type rows struct {
	n     int
	err   error
	years []int
}

func (s *rows) Bookings(_ context.Context, year int) iter.Seq2[Booking, error] {
	s.years = append(s.years, year)
	return func(yield func(Booking, error) bool) {
		for i := range s.n {
			if !yield(booking(i), nil) {
				return
			}
		}
		if s.err != nil {
			yield(Booking{}, s.err)
		}
	}
}

func booking(i int) Booking {
	guest := fmt.Sprintf(`Lind, Bo "the %dth"`, i)
	switch i % 10 {
	case 3:
		guest = "Lind\nand family"
	case 5:
		guest = " Lind "
	case 7:
		guest = "=Lind"
	}
	return Booking{
		Site:    "Lakeside",
		Guest:   guest,
		Arrival: fmt.Sprintf("2026-07-%02d", i%28+1),
		Nights:  i%14 + 1,
		Cents:   i*995 + 5,
	}
}

func serve(t *testing.T, s Source) *httptest.Server {
	mux := http.NewServeMux()
	mux.Handle("GET /bookings/{year}", Export(s))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestTheFile(t *testing.T) {
	for _, n := range []int{0, 1, 3000} {
		s := &rows{n: n}
		resp, err := http.Get(serve(t, s).URL + "/bookings/2026")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("a year with %d bookings: %s, want 200 OK", n, resp.Status)
		}
		if got := resp.Header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
			t.Errorf("Content-Type is %q, want text/csv; charset=utf-8", got)
		}
		if got := resp.Header.Get("Content-Disposition"); !strings.Contains(got, "bookings-2026.csv") {
			t.Errorf("Content-Disposition is %q, want one with the file name bookings-2026.csv", got)
		}
		lines, err := csv.NewReader(resp.Body).ReadAll()
		if err != nil {
			t.Fatalf("a year with %d bookings: the file cannot be read: %v", n, err)
		}
		if len(lines) != n+1 {
			t.Fatalf("a year with %d bookings gave a file with %d lines, want %d", n, len(lines), n+1)
		}
		if got := strings.Join(lines[0], ","); got != "guest,arrival,nights,amount" {
			t.Errorf("the first line is %q, want guest,arrival,nights,amount", got)
		}
		for i, line := range lines[1:] {
			b := booking(i)
			want := fmt.Sprintf("%s,%s,%d,%d.%02d", b.Guest, b.Arrival, b.Nights, b.Cents/100, b.Cents%100)
			if got := strings.Join(line, ","); got != want {
				t.Fatalf("booking %d is %q, want %q", i, got, want)
			}
		}
		if len(s.years) != 1 || s.years[0] != 2026 {
			t.Errorf("the Source was asked for the years %v, want [2026]", s.years)
		}
	}
}

func TestNotAYear(t *testing.T) {
	s := &rows{n: 1}
	resp, err := http.Get(serve(t, s).URL + "/bookings/last")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || len(s.years) != 0 {
		t.Errorf("GET /bookings/last: %s, and the Source was asked %d times, want 400 and none", resp.Status, len(s.years))
	}
}

// A browser knows two signs of a failed download: the status, and a connection that
// ends before the file does.
func TestSourceFails(t *testing.T) {
	for _, n := range []int{0, 1, 1100, 20_000} {
		srv := serve(t, &rows{n: n, err: errors.New("connection to the database lost")})
		resp, err := http.Get(srv.URL + "/bookings/2026")
		if err != nil {
			continue // cut before the answer began
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err == nil && resp.StatusCode < 500 {
			t.Errorf("the Source failed after %d bookings, and the browser got %s and a file with %d lines that looks finished", n, resp.Status, strings.Count(string(body), "\n"))
		}
	}
}

// endless gives bookings until its ctx ends, or for five seconds. Then it reports
// whether it was ctx.
type endless struct{ stopped chan bool }

func (s endless) Bookings(ctx context.Context, _ int) iter.Seq2[Booking, error] {
	return func(yield func(Booking, error) bool) {
		defer func() { s.stopped <- ctx.Err() != nil }()
		for start := time.Now(); ctx.Err() == nil && time.Since(start) < 5*time.Second; {
			time.Sleep(time.Millisecond) // the database takes its time
			if !yield(booking(1), nil) {
				return
			}
		}
		yield(Booking{}, errors.New("stopped"))
	}
}

func TestVisitorLeaves(t *testing.T) {
	s := endless{make(chan bool, 1)}
	srv := serve(t, s)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", srv.URL+"/bookings/2026", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := http.DefaultClient.Do(req); err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	if !<-s.stopped {
		t.Error("the visitor left after 0.1 seconds, and the Source was read for 5 seconds without hearing of it: its ctx has not ended")
	}
}
