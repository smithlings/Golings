// Summarize works on the log of a quiet day. On a busy one the slow requests
// have strange durations, one line number in an error was wrong, and once half a
// log was reported as a whole one. These are separate faults.
//
// Each line is "METHOD PATH STATUS DURATION", for example
//
//	GET /courses/7 200 12ms
//
// bufio.Scanner reads a reader line by line. Check scanner.Err() after the
// loop. Number lines from 1 in error messages, the way editors do: every line
// of the input counts, also one that is skipped.
//
// Ask yourself: What should happen to a line that does not parse?
//
// Done when:
//
//   - Summarize returns a Summary of the requests, the errors (status 500 and
//     above) and the slowest duration.
//   - It skips blank lines.
//   - It logs each request slower than slow at Warn, with msg "slow request"
//     and the attributes path and duration_ms (an integer). A request that took
//     exactly slow is not logged.
//   - For a line that does not parse, or has more or fewer than these four
//     fields, it returns an error that wraps
//     ErrMalformed and names the line, such as "line 3".
//   - When reading r fails, it returns an error that wraps the one from r, also
//     when that happens in the middle of a line. The Scanner still hands over the
//     half line that it has.
package accesslog

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

var ErrMalformed = errors.New("malformed log line")

type Summary struct {
	Requests int
	Errors   int
	Slowest  time.Duration
}

func Summarize(r io.Reader, logger *slog.Logger, slow time.Duration) (Summary, error) {
	var s Summary
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		if scanner.Err() != nil {
			break // reading failed, and this is only the beginning of a line
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 4 {
			return Summary{}, fmt.Errorf("line %d: want 4 fields, got %d: %w", n, len(fields), ErrMalformed)
		}
		path := fields[1]
		status, err := strconv.Atoi(fields[2])
		if err != nil {
			return Summary{}, fmt.Errorf("line %d: status %q: %w", n, fields[2], ErrMalformed)
		}
		took, err := time.ParseDuration(fields[3])
		if err != nil {
			return Summary{}, fmt.Errorf("line %d: duration %q: %w", n, fields[3], ErrMalformed)
		}

		s.Requests++
		if status >= 500 {
			s.Errors++
		}
		s.Slowest = max(s.Slowest, took)
		if took > slow {
			logger.Warn("slow request", "path", path, "duration_ms", took.Milliseconds())
		}
	}
	if err := scanner.Err(); err != nil {
		return Summary{}, err
	}
	return s, nil
}
