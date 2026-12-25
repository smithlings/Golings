// Ten programs run a shop, and each writes its own log. When something goes wrong, somebody
// opens ten windows and jumps back and forth. They want to read one log.
//
// The programs are still running. Next waits until its program has written another line, and
// that can take a while. When a program has ended, Next returns io.EOF after its last line.
//
// This is a puzzle. Fill in PREDICT.md first. The first failing test is the next small step.
//
// Done when: ranging over Merge(logs) gives every Line of every Log, the earliest first.
//
//   - Each Log is in order already. Lines with the same time come in the order of logs, and
//     lines of one Log stay in their order. A line without a time has the zero Time, which is
//     earlier than any other.
//   - Merge needs the first line of every Log before it can give one. After that it asks a Log
//     for its next line only when the loop is done with the line before from that Log, so
//     that a finished line never waits for one that is not written yet.
//   - Merge asks nobody before the loop starts. When the loop breaks, Merge asks nobody any
//     more, and leaves nothing running.
//   - When Next returns another error, nobody knows which line comes next. The loop gets that
//     error, wrapped, with the number of the Log in it, counted from 1. It is the last thing
//     that the loop gets.
//   - The slice logs stays as it is. One loop reads the logs, there is no second one.
package mergedlogs

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"time"
)

// Line is one line of a log.
type Line struct {
	At   time.Time
	Text string
}

// Log is the log of one program. Next returns its next line.
type Log interface {
	Next() (Line, error)
}

// Merge reads all logs as one.
func Merge(logs []Log) iter.Seq2[Line, error] {
	return func(yield func(Line, error) bool) {
		// The next line of each log. nil means that we have to ask for it.
		next := make([]*Line, len(logs))
		ended := make([]bool, len(logs))
		for {
			first := -1
			for i, log := range logs {
				if ended[i] {
					continue
				}
				if next[i] == nil {
					line, err := log.Next()
					if errors.Is(err, io.EOF) {
						ended[i] = true
						continue
					}
					if err != nil {
						yield(Line{}, fmt.Errorf("log %d: %w", i+1, err))
						return
					}
					next[i] = &line
				}
				if first < 0 || next[i].At.Before(next[first].At) {
					first = i
				}
			}
			if first < 0 {
				return
			}
			line := *next[first]
			next[first] = nil
			if !yield(line, nil) {
				return
			}
		}
	}
}
