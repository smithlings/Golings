package slogex

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestLogRequest(t *testing.T) {
	var buf bytes.Buffer
	LogRequest(NewLogger(&buf), "GET", "/courses/7", 200, 42*time.Millisecond)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("got %d log lines, want 1 (Debug should be dropped):\n%s", len(lines), buf.String())
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v\n%s", err, lines[0])
	}
	want := map[string]any{
		"level": "INFO", "msg": "request", "method": "GET", "path": "/courses/7",
		"status": float64(200), "duration_ms": float64(42),
	}
	for key, value := range want {
		if entry[key] != value {
			t.Errorf("attribute %q = %v, want %v", key, entry[key], value)
		}
	}
}
