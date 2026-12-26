package thumbnails

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

var errCorrupt = errors.New("corrupt header")

func open(path string) error {
	if strings.HasSuffix(path, ".bad") {
		return errCorrupt
	}
	return nil
}

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		paths   []string
		workers int
		failed  []int
	}{
		{"all fine", []string{"a.png", "b.png", "c.png"}, 2, nil},
		{"one bad", []string{"a.png", "b.bad", "c.png"}, 2, []int{2}},
		{"two bad", []string{"a.bad", "b.png", "c.bad", "d.png", "e.png"}, 3, []int{1, 3}},
		{"all bad, one worker", []string{"x.bad", "y.bad"}, 1, []int{1, 2}},
		{"no jobs", nil, 4, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			p := &Processor{Log: slog.New(slog.NewTextHandler(&logs, nil)), Open: open}
			var jobs []Job
			for i, path := range tt.paths {
				jobs = append(jobs, Job{ID: i + 1, Path: path})
			}
			err := p.Run(jobs, tt.workers)

			if len(tt.failed) == 0 {
				if err != nil {
					t.Errorf("Run = %v, want nil", err)
				}
				if logs.Len() != 0 {
					t.Errorf("nothing failed, but the log has:\n%s", logs.String())
				}
				return
			}
			if !errors.Is(err, errCorrupt) {
				t.Fatalf("errors.Is(err, errCorrupt) = false for %v", err)
			}
			lines := strings.Split(err.Error(), "\n")
			if len(lines) != len(tt.failed) {
				t.Fatalf("error has %d lines, want %d:\n%v", len(lines), len(tt.failed), err)
			}
			for i, id := range tt.failed {
				prefix := "job " + string(rune('0'+id)) + ": "
				if !strings.HasPrefix(lines[i], prefix) {
					t.Errorf("error line %d = %q, want prefix %q", i, lines[i], prefix)
				}
			}
			logged := strings.Split(strings.TrimSpace(logs.String()), "\n")
			if len(logged) != len(tt.failed) {
				t.Errorf("%d failed jobs produced %d log lines, want one each:\n%s",
					len(tt.failed), len(logged), logs.String())
			}
			for _, id := range tt.failed {
				needle := "job " + string(rune('0'+id)) + ": open"
				if n := strings.Count(logs.String(), needle); n != 1 {
					t.Errorf("job %d appears in the log %d times, want 1:\n%s", id, n, logs.String())
				}
			}
		})
	}
}
