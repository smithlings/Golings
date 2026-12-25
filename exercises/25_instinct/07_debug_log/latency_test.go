package debuglog

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// morningLog is a small night of traffic. GET /orders/{id} has 20
// requests taking 1ms to 20ms, so its p50 is 10ms and its p95 is 19ms.
func morningLog() string {
	var b strings.Builder
	b.WriteString("# access log, night of 2026-12-16\n")
	for i := range 20 {
		status := 200
		if i == 7 {
			status = 503
		}
		fmt.Fprintf(&b, "2026-12-17T02:%02d:00Z GET /orders/%d?expand=items %d %dms\n", i, 1000+i, status, i+1)
	}
	for i, ms := range []int{3, 1, 2, 9, 2} {
		fmt.Fprintf(&b, "2026-12-17T03:%02d:00Z GET /health 200 %dms\n", i, ms)
	}
	for i, ms := range []int{40, 10, 30, 20} {
		fmt.Fprintf(&b, "2026-12-17T04:%02d:00Z POST /orders/ 201 %dms\n", i, ms)
	}
	for i := range 11 {
		fmt.Fprintf(&b, "2026-12-17T05:%02d:00Z GET /search?q=go 200 %dms\n", i, 55-5*i)
	}
	b.WriteString("2026-12-17T04:30:00Z GET /health 200\n")       // malformed
	b.WriteString("2026-12-17T07:00:00Z GET /health 200 900ms\n") // after the window
	b.WriteString("\n")
	return b.String()
}

func TestReport(t *testing.T) {
	c := NewCollector(Window{To: time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)})
	if err := c.Read(strings.NewReader(morningLog())); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Report(&out, c); err != nil {
		t.Fatal(err)
	}
	want := `GET /orders/{id}  n=20  err=5.0%  p50=10ms  p95=19ms
GET /search       n=11  err=0.0%  p50=30ms  p95=55ms
GET /health       n=5  err=0.0%  p50=2ms  p95=9ms
POST /orders      n=4  err=0.0%  p50=20ms  p95=40ms
skipped=2
`
	if out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}
}

// evidence finds what somebody who looked can write down: a field of the report,
// a duration or a status, or a line of latency.go.
var evidence = regexp.MustCompile(`\b(?:n|err|p50|p95|skipped)=\d|\b(\d+ms|\d{3})\b|latency\.go:(\d+)`)

// hasEvidence reports whether text names a field of the report, a duration or a
// status of the test log, or a line with code.
func hasEvidence(t *testing.T, text string) bool {
	t.Helper()
	src, err := os.ReadFile("latency.go")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(src), "\n")
	logged := strings.Fields(morningLog())
	for _, m := range evidence.FindAllStringSubmatch(text, -1) {
		switch value, line := m[1], m[2]; {
		case line != "":
			if n, _ := strconv.Atoi(line); n >= 1 && n <= len(lines) && strings.TrimSpace(lines[n-1]) != "" {
				return true
			}
		case value == "" || slices.Contains(logged, value):
			return true
		}
	}
	return false
}

// TestLog checks the shape of LOG.md: at least 3 "## " entries, each with
// the four "### " sections, text under every one of them, and some evidence. It
// cannot judge whether the reasoning is real. Comparing with the reference log in
// solutions/ is the only check on that.
func TestLog(t *testing.T) {
	src, err := os.ReadFile("LOG.md")
	if err != nil {
		t.Fatal(err)
	}
	sections := []string{"Hypothesis", "Test", "Result", "Dead ends"}
	type entry struct {
		title string
		text  map[string]string
	}
	var entries []*entry
	var section string
	for line := range strings.Lines(string(src)) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "## "):
			entries = append(entries, &entry{title: line[3:], text: map[string]string{}})
			section = ""
		case strings.HasPrefix(line, "### "):
			section = strings.TrimSpace(line[4:])
		case len(entries) > 0 && section != "" && line != "" && !strings.HasPrefix(line, "<!--"):
			entries[len(entries)-1].text[section] += line + " "
		}
	}
	if len(entries) < 3 {
		t.Errorf("LOG.md has %d entries, want at least 3: add a \"## \" entry for each attempt", len(entries))
	}
	for _, e := range entries {
		for _, s := range sections {
			if e.text[s] == "" {
				t.Errorf("LOG.md entry %q: section %q is missing or empty", e.title, s)
			}
		}
		if seen := e.text["Test"] + e.text["Result"]; seen != "" && !hasEvidence(t, seen) {
			t.Errorf("LOG.md entry %q: Test and Result name nothing that you saw. Which number in the report or in the test log, or which line of latency.go, made you decide? Write it down as it stands there", e.title)
		}
	}
}
