package debuglog

import (
	"fmt"
	"os"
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
GET /health       n=5  err=0.0%  p50=2ms  p95=9ms
POST /orders      n=4  err=0.0%  p50=20ms  p95=40ms
skipped=2
`
	if out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}
}

// TestLog checks the shape of LOG.md: at least 3 "## " entries, each with
// the four "### " sections, and text under every one of them. It cannot
// judge whether the reasoning is real; comparing with the reference log in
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
			entries[len(entries)-1].text[section] += line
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
	}
}
