// Wrong: a line with a field too many is read as if it were fine.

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
		if len(fields) < 4 {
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
