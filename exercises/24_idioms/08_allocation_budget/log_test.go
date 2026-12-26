package allocationbudget

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

var start = time.Date(2026, 3, 14, 9, 30, 0, 0, time.UTC)

var ordinary = Entry{start, "GET", "/courses/412/lessons?page=2", 200, 12 * time.Millisecond}

func TestWriteAllocations(t *testing.T) {
	log := New(io.Discard)
	allocs := testing.AllocsPerRun(200, func() {
		if err := log.Write(ordinary); err != nil {
			t.Fatal(err)
		}
	})
	// One is enough, or none. The race detector, which the runner turns on, makes
	// a sync.Pool forget some of what it holds, so there is room for that.
	if allocs > 3 {
		t.Errorf("Write makes %.0f allocations for one entry, want at most 3", allocs)
	}
}

func BenchmarkWrite(b *testing.B) {
	log := New(io.Discard)
	for b.Loop() {
		if err := log.Write(ordinary); err != nil {
			b.Fatal(err)
		}
	}
}

// calls remembers what each call to Write got, as its own copy.
type calls []string

func (c *calls) Write(p []byte) (int, error) {
	*c = append(*c, string(p))
	return len(p), nil
}

func TestWriteFormat(t *testing.T) {
	paris := time.FixedZone("CET", 3600)
	var got calls
	log := New(&got)
	for _, tt := range []struct {
		entry Entry
		want  string
	}{
		{ordinary, `time=2026-03-14T09:30:00Z method=GET path="/courses/412/lessons?page=2" status=200 ms=12`},
		{Entry{start.In(paris), "POST", "/", 404, 1999 * time.Microsecond}, `time=2026-03-14T09:30:00Z method=POST path="/" status=404 ms=1`},
		{Entry{start, "GET", "/a\"b\nc/é", 500, 0}, `time=2026-03-14T09:30:00Z method=GET path="/a\"b\nc/é" status=500 ms=0`},
		{Entry{start, "GET", "/" + strings.Repeat("x", 600), 200, 3 * time.Second}, `time=2026-03-14T09:30:00Z method=GET path="/` + strings.Repeat("x", 600) + `" status=200 ms=3000`},
		{Entry{start, "PUT", "/x", 200, time.Second}, `time=2026-03-14T09:30:00Z method=PUT path="/x" status=200 ms=1000`},
	} {
		got = nil
		if err := log.Write(tt.entry); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0] != tt.want+"\n" {
			t.Errorf("Write(%+v) made these calls to the writer:\n\t%q\nwant one:\n\t%q", tt.entry, []string(got), tt.want+"\n")
		}
	}
}

func TestSlowest(t *testing.T) {
	log := New(io.Discard)
	if got := log.Slowest(); got != nil {
		t.Errorf("Slowest = %q before any Write, want nil", got)
	}
	write := func(path string, took time.Duration) {
		t.Helper()
		if err := log.Write(Entry{start, "GET", path, 200, took}); err != nil {
			t.Fatal(err)
		}
	}
	line := func(path string, ms int) string {
		return fmt.Sprintf("time=2026-03-14T09:30:00Z method=GET path=%q status=200 ms=%d\n", path, ms)
	}

	write("/report", 800*time.Millisecond)
	report := log.Slowest() // the health page keeps this one
	write("/health", time.Millisecond)
	if got, want := string(log.Slowest()), line("/report", 800); got != want {
		t.Errorf("after /report took 800ms and /health 1ms, Slowest = %q, want %q", got, want)
	}
	write("/export", 900*time.Millisecond)
	if got, want := string(log.Slowest()), line("/export", 900); got != want {
		t.Errorf("after /export took 900ms, Slowest = %q, want %q", got, want)
	}
	if want := line("/report", 800); string(report) != want {
		t.Errorf("the line Slowest returned first was %q and now reads %q. A later Write changed a slice that somebody else holds", want, report)
	}
}

func TestWriteFromManyGoroutines(t *testing.T) {
	var out bytes.Buffer
	log := New(&out)
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			if err := log.Write(Entry{start, "GET", fmt.Sprintf("/courses/%d", i), 200, time.Duration(i) * time.Millisecond}); err != nil {
				t.Error(err)
			}
			log.Slowest()
		})
	}
	wg.Wait()
	for i := range 50 {
		want := fmt.Sprintf("time=2026-03-14T09:30:00Z method=GET path=\"/courses/%d\" status=200 ms=%d\n", i, i)
		if n := strings.Count(out.String(), want); n != 1 {
			t.Errorf("50 goroutines wrote one line each, and %q is in the log %d times, want once", want, n)
		}
	}
}
