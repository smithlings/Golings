package loglevel

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name string
		want string // which of the four messages should appear
	}{
		{"debug", "debug info warn error"},
		{"info", "info warn error"},
		{"WARN", "warn error"},
		{"Error", "error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger, err := NewLogger(&buf, tt.name)
			if err != nil {
				t.Fatalf("NewLogger(%q): %v", tt.name, err)
			}
			logger.Debug("debug")
			logger.Info("info")
			logger.Warn("warn")
			logger.Error("error")
			var got []string
			for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
				_, msg, _ := strings.Cut(line, "msg=")
				got = append(got, msg)
			}
			if strings.Join(got, " ") != tt.want {
				t.Errorf("NewLogger(%q) logged %q, want %q", tt.name, got, strings.Fields(tt.want))
			}
		})
	}
}

func TestNewLoggerUnknownName(t *testing.T) {
	for _, name := range []string{"verbose", "trace", "", "warning"} {
		var buf bytes.Buffer
		logger, err := NewLogger(&buf, name)
		if err == nil {
			t.Errorf("NewLogger(%q) = %v, nil; want an error for a name that is not a level", name, logger)
			continue
		}
		if !strings.Contains(err.Error(), name) {
			t.Errorf("NewLogger(%q) error %q should include the name", name, err)
		}
	}
}
