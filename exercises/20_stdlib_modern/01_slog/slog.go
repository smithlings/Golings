// I AM NOT DONE

// log/slog (Go 1.21) is the standard structured logger. Instead of
// formatting values into a sentence, you log a short message plus key-value
// attributes, and a handler decides the output format:
//
//	logger.Warn("disk almost full", "mount", "/var", "free_pct", 4)
//	// text: time=... level=WARN msg="disk almost full" mount=/var free_pct=4
//	// JSON: {"time":"...","level":"WARN","msg":"disk almost full",...}
//
// Log tools can filter and group by the attributes without parsing a
// sentence. The handler's Level drops anything less severe. Take the
// io.Writer (or the *slog.Logger) as a parameter so tests can capture it.
//
// Ask yourself: Who reads a log line, and what does its structure let them do?
//
// Done when: LogRequest, on a logger from NewLogger, writes exactly one JSON
// line: level INFO, msg "request", and the attributes method, path, status
// and duration_ms. Debug messages are dropped.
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
