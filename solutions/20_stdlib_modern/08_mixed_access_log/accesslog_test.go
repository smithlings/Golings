package accesslog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

const logText = `GET /courses 200 12ms
POST /enroll 201 340ms

GET /courses/7 500 1.2s
GET /health 200 900µs
DELETE /courses/7 503 2s
`

func TestSummarize(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	got, err := Summarize(strings.NewReader(logText), logger, time.Second)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	want := Summary{Requests: 5, Errors: 2, Slowest: 2 * time.Second}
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
		paths = append(paths, fmt.Sprintf("%s %dms", entry.Path, entry.DurationMS))
	}
	if strings.Join(paths, ", ") != "/courses/7 1200ms, /courses/7 2000ms" {
		t.Errorf("slow requests logged = %v; want the 1.2s and 2s requests with path and duration_ms", paths)
	}
}

func TestSummarizeMalformed(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	for _, input := range []string{
		"GET /a 200 1ms\nGET /b OK 1ms\n",
		"GET /a 200 1ms\nGET /b 200 fast\n",
		"GET /a 200 1ms\nGET /b\n",
	} {
		_, err := Summarize(strings.NewReader(input), logger, time.Second)
		if !errors.Is(err, ErrMalformed) {
			t.Errorf("Summarize(%q) error = %v; want one wrapping ErrMalformed", input, err)
			continue
		}
		if !strings.Contains(err.Error(), "line 2") {
			t.Errorf("error %q should name line 2", err)
		}
	}
}
