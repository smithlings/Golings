package bigexport

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"bufio"
	"context"
	"errors"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	os.Exit(m.Run())
}

// group is a Source that looks at the memory in use while it is read.
type group struct {
	n     int
	err   error
	start uint64
	most  uint64
}

func (s *group) Bookings(context.Context, int) iter.Seq2[Booking, error] {
	return func(yield func(Booking, error) bool) {
		s.start = live()
		for i := range s.n {
			if i%50_000 == 49_999 {
				s.most = max(s.most, live())
			}
			if !yield(Booking{"Lakeside", "Ada Okafor", "2026-07-04", 7, 12950}, nil) {
				return
			}
		}
		if s.err != nil {
			yield(Booking{}, s.err)
		}
	}
}

func live() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func serve(t *testing.T, s Source) string {
	mux := http.NewServeMux()
	mux.Handle("GET /bookings/{year}", Export(s))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL + "/bookings/2026"
}

func TestTheWholeGroup(t *testing.T) {
	s := &group{n: 300_000}
	resp, err := http.Get(serve(t, s))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	n := 0
	lines := bufio.NewScanner(resp.Body)
	for ; lines.Scan(); n++ {
		want := "Lakeside,Ada Okafor,2026-07-04,7,129.50"
		if n == 0 {
			want = "site,guest,arrival,nights,amount"
		}
		if lines.Text() != want {
			t.Fatalf("line %d is %q, want %q", n+1, lines.Text(), want)
		}
	}
	if err := lines.Err(); err != nil || resp.StatusCode != http.StatusOK || n != 300_001 {
		t.Errorf("%s, %d lines, %v, want 200 OK and 300001 lines", resp.Status, n, err)
	}
	if more := int64(s.most) - int64(s.start); more > 4<<20 {
		t.Errorf("the server held %d MB more while it worked on 300,000 bookings, want at most 4 MB", more>>20)
	}
}

func TestSourceFails(t *testing.T) {
	for _, n := range []int{0, 1100, 20_000} {
		resp, err := http.Get(serve(t, &group{n: n, err: errors.New("connection to the database lost")}))
		if err != nil {
			continue
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err == nil && resp.StatusCode < 500 {
			t.Errorf("the Source failed after %d bookings, and the browser got a file with %d lines that looks finished", n, strings.Count(string(body), "\n"))
		}
	}
}
