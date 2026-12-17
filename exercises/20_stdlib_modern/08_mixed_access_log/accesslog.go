// I AM NOT DONE

// This exercise summarises an access log. It uses strings.Fields, strconv,
// time.ParseDuration, bufio.Scanner, wrapped errors, structs and slog.
//
// Each line is "METHOD PATH STATUS DURATION", for example
//
//	GET /courses/7 200 12ms
//
// bufio.Scanner reads a reader line by line. Check scanner.Err() after the
// loop. Number lines from 1 in error messages, the way editors do.
//
// TODO: implement Summarize. It should:
//   - count requests, and errors (status 500 and above)
//   - record the slowest duration
//   - log every request slower than slow at Warn level with the message
//     "slow request" and the attributes path and duration_ms (an integer,
//     as in the slog exercise)
//   - skip blank lines
//   - return an error wrapping ErrMalformed and naming the line number for
//     a line that does not parse
//
// Ask yourself: What should happen to a line that does not parse?
package accesslog

import (
	"errors"
	"io"
	"log/slog"
	"time"
)

var ErrMalformed = errors.New("malformed log line")

type Summary struct {
	Requests int
	Errors   int
	Slowest  time.Duration
}

func Summarize(r io.Reader, logger *slog.Logger, slow time.Duration) (Summary, error) {
	return Summary{}, errors.New("not implemented")
}
