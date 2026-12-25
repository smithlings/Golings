package accesslog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

const logText = `GET /courses 200 12ms
POST /enroll 201 340ms

GET /courses/7 500 1.2s
GET /health 200 900µs
GET /report 200 1s
DELETE /courses/7 503 2s
`

func TestSummarize(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	got, err := Summarize(strings.NewReader(logText), logger, time.Second)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	want := Summary{Requests: 6, Errors: 2, Slowest: 2 * time.Second}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}

	var paths []string
	for line := range strings.Lines(buf.String()) {
		var entry struct {
			Level, Msg, Path string
			DurationMS       int64 `json:"duration_ms"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %v\n%s", err, line)
		}
		if entry.Level != "WARN" || entry.Msg != "slow request" {
			t.Errorf("log entry = %+v; want level WARN and msg %q", entry, "slow request")
		}
		paths = append(paths, fmt.Sprintf("%s duration_ms=%d", entry.Path, entry.DurationMS))
	}
	if strings.Join(paths, ", ") != "/courses/7 duration_ms=1200, /courses/7 duration_ms=2000" {
		t.Errorf("slow requests logged = %v; want only the 1.2s and 2s requests (1s is not slower than 1s), with path and duration_ms in milliseconds", paths)
	}
}

func TestSummarizeMalformed(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	for _, input := range []string{
		"GET /a 200 1ms\nGET /b OK 1ms\n",
		"GET /a 200 1ms\nGET /b 200 fast\n",
		"GET /a 200 1ms\nGET /b\n",
		"GET /a 200 1ms\nGET /b 200 1ms extra\n",
		"\nGET /b 200 fast\n", // the blank line is line 1
	} {
		_, err := Summarize(strings.NewReader(input), logger, time.Second)
		if !errors.Is(err, ErrMalformed) {
			t.Errorf("Summarize(%q) error = %v; want one wrapping ErrMalformed", input, err)
			continue
		}
		if !strings.Contains(err.Error(), "line 2") {
			t.Errorf("Summarize(%q) error = %q, want it to name line 2, where an editor shows the bad line", input, err)
		}
	}
}

func TestSummarizeReadFails(t *testing.T) {
	errDisk := errors.New("disk read error")
	for _, tt := range []struct{ when, before string }{
		{"after 2 lines", "GET /a 200 1ms\nGET /b 200 1ms\n"},
		{"in the middle of line 2", "GET /a 200 1ms\nGET /b 2"},
	} {
		r := io.MultiReader(strings.NewReader(tt.before), iotest.ErrReader(errDisk))
		got, err := Summarize(r, slog.New(slog.DiscardHandler), time.Second)
		if !errors.Is(err, errDisk) {
			t.Errorf("Summarize = %+v, %v when reading fails %s, want an error that wraps %q: the disk is broken, not the log", got, err, tt.when, errDisk)
		}
	}
}
