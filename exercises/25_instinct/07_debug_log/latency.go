// I AM NOT DONE

// The morning latency report is wrong: on-call says p95 for some routes
// is always the slowest request, and p50 looks high. (95 of 100 requests
// take no longer than p95, and half no longer than p50.) Find out why. In a
// file this long, guessing and editing at random costs an hour. Write
// down what you think, how you will test it, and what happened, before
// you change the next thing. The log shows you which ideas you already
// ruled out, and makes a handover readable.
//
// Done when:
//
//   - Report, given a NewCollector for a Window that has read the log, prints
//     the right count, error rate, p50 and p95 for every route.
//   - LOG.md has at least 3 entries, one per attempt, each with Hypothesis,
//     Test, Result and Dead ends filled in. Small attempts count, and so do
//     ideas that turned out wrong.
//   - Test or Result of each entry names something that you saw: a number from
//     the report or from the test log, with its unit, or a line of latency.go,
//     written as file:line. The test looks only for that. It cannot judge
//     whether an entry is any good.
//   - Then compare your log with the one in solutions/.
package debuglog

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Entry is one parsed access log line:
//
//	2026-12-17T09:00:01Z GET /orders/1042?expand=items 200 35ms
type Entry struct {
	At       time.Time
	Method   string
	Path     string
	Status   int
	Duration time.Duration
}

// ErrMalformed marks a line that does not have the five expected fields.
var ErrMalformed = errors.New("malformed log line")

// ParseLine parses one access log line.
func ParseLine(line string) (Entry, error) {
	fields := strings.Fields(line)
	if len(fields) != 5 {
		return Entry{}, fmt.Errorf("%w: %d fields in %q", ErrMalformed, len(fields), line)
	}
	at, err := time.Parse(time.RFC3339, fields[0])
	if err != nil {
		return Entry{}, fmt.Errorf("parse time: %w", err)
	}
	status, err := strconv.Atoi(fields[3])
	if err != nil {
		return Entry{}, fmt.Errorf("parse status: %w", err)
	}
	if status < 100 || status > 599 {
		return Entry{}, fmt.Errorf("%w: status %d", ErrMalformed, status)
	}
	d, err := time.ParseDuration(fields[4])
	if err != nil {
		return Entry{}, fmt.Errorf("parse duration: %w", err)
	}
	return Entry{
		At:       at,
		Method:   fields[1],
		Path:     fields[2],
		Status:   status,
		Duration: d,
	}, nil
}

// Route turns a request path into the route it was served by: the query
// string is dropped, numeric and hex IDs become {id}, and a trailing slash
// is removed, so /orders/1042?expand=items and /orders/7/ both count as
// /orders/{id}.
func Route(path string) string {
	path, _, _ = strings.Cut(path, "?")
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		return "/"
	}
	segs := strings.Split(path, "/")
	for i, s := range segs {
		if isID(s) {
			segs[i] = "{id}"
		}
	}
	return strings.Join(segs, "/")
}

// isID reports whether a path segment looks like a generated ID: all
// digits, or a hex string of at least 8 characters.
func isID(s string) bool {
	if s == "" {
		return false
	}
	digits, hex := true, len(s) >= 8
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
			digits = false
		default:
			return false
		}
	}
	return digits || hex
}

// Window limits a report to entries in [From, To). A zero bound is open.
type Window struct {
	From, To time.Time
}

func (w Window) contains(t time.Time) bool {
	if !w.From.IsZero() && t.Before(w.From) {
		return false
	}
	if !w.To.IsZero() && !t.Before(w.To) {
		return false
	}
	return true
}

// Stats holds the numbers for one route.
type Stats struct {
	Key       string // "GET /orders/{id}"
	Count     int
	Errors    int // responses with status 500 or above
	durations []time.Duration
}

// ErrorRate is the share of requests that failed on the server, 0 to 1.
func (s *Stats) ErrorRate() float64 {
	if s.Count == 0 {
		return 0
	}
	return float64(s.Errors) / float64(s.Count)
}

// Percentile returns the nearest-rank percentile p (0 < p <= 1) of the
// route's durations: the smallest duration that at least p of the requests
// were as fast as.
func (s *Stats) Percentile(p float64) time.Duration {
	return percentile(s.durations, p)
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	i := int(p * float64(len(sorted)))
	return sorted[min(i, len(sorted)-1)]
}

// Collector groups entries by route.
type Collector struct {
	window  Window
	byKey   map[string]*Stats
	skipped int
}

// NewCollector returns a Collector that keeps entries inside w.
func NewCollector(w Window) *Collector {
	return &Collector{window: w, byKey: make(map[string]*Stats)}
}

// Add records one entry.
func (c *Collector) Add(e Entry) {
	if !c.window.contains(e.At) {
		c.skipped++
		return
	}
	key := e.Method + " " + Route(e.Path)
	s, ok := c.byKey[key]
	if !ok {
		s = &Stats{Key: key}
		c.byKey[key] = s
	}
	s.Count++
	if e.Status >= 500 {
		s.Errors++
	}
	s.durations = append(s.durations, e.Duration)
}

// Read parses every line from r. Blank lines and lines starting with #
// are ignored; a malformed line is counted and skipped, any other error
// stops the read.
func (c *Collector) Read(r io.Reader) error {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e, err := ParseLine(line)
		if errors.Is(err, ErrMalformed) {
			c.skipped++
			continue
		}
		if err != nil {
			return fmt.Errorf("read log: %w", err)
		}
		c.Add(e)
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("read log: %w", err)
	}
	return nil
}

// Skipped reports how many lines were outside the window or malformed.
func (c *Collector) Skipped() int { return c.skipped }

// Stats returns every route, busiest first, ties by key.
func (c *Collector) Stats() []*Stats {
	out := make([]*Stats, 0, len(c.byKey))
	for _, s := range c.byKey {
		slices.Sort(s.durations)
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b *Stats) int {
		if n := cmp.Compare(b.Count, a.Count); n != 0 {
			return n
		}
		return cmp.Compare(a.Key, b.Key)
	})
	return out
}

// Report writes one line per route:
//
//	GET /orders/{id}  n=20  err=5.0%  p50=12ms  p95=40ms
//
// and a final line with the number of skipped lines.
func Report(w io.Writer, c *Collector) error {
	stats := c.Stats()
	width := 0
	for _, s := range stats {
		width = max(width, len(s.Key))
	}
	for _, s := range stats {
		_, err := fmt.Fprintf(w, "%-*s  n=%d  err=%.1f%%  p50=%v  p95=%v\n",
			width, s.Key, s.Count, 100*s.ErrorRate(),
			s.Percentile(0.50), s.Percentile(0.95))
		if err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	if _, err := fmt.Fprintf(w, "skipped=%d\n", c.Skipped()); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}
