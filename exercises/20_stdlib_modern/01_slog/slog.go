// I AM NOT DONE

// log/slog (Go 1.21) is the standard structured logger. Instead of
// formatting values into a sentence, you log a short message plus key-value
// attributes, and a handler decides the output format:
//
//	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
//	logger.Warn("disk almost full", "mount", "/var", "free_pct", 4)
//	// {"time":"...","level":"WARN","msg":"disk almost full","mount":"/var","free_pct":4}
//
// Log tools can filter and group by the attributes without parsing a
// sentence. The handler's Level drops anything less severe. Take the
// io.Writer (or the *slog.Logger) as a parameter so tests can capture it.
//
// TODO:
//  1. Make NewLogger write JSON, and drop Debug messages.
//  2. Make LogRequest log the message "request" with the attributes
//     method, path, status and duration_ms, instead of one formatted string.
//
// Ask yourself: Who reads a log line, and what does its structure let them do?
package slogex

import (
	"fmt"
	"io"
	"log/slog"
	"time"
)

func NewLogger(w io.Writer) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func LogRequest(logger *slog.Logger, method, path string, status int, took time.Duration) {
	logger.Debug("handling request")
	logger.Info(fmt.Sprintf("request %s %s -> %d in %dms", method, path, status, took.Milliseconds()))
}
