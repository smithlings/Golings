// Wrong: it takes a line from each log and sorts these, but the second line of one log can be earlier than the first of another.

package mergedlogs

import (
	"errors"
	"io"
	"iter"
	"slices"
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
		for {
			var round []Line
			for _, log := range logs {
				line, err := log.Next()
				if errors.Is(err, io.EOF) {
					continue
				}
				if err != nil {
					yield(Line{}, err)
					return
				}
				round = append(round, line)
			}
			if len(round) == 0 {
				return
			}
			slices.SortStableFunc(round, func(a, b Line) int { return a.At.Compare(b.At) })
			for _, line := range round {
				if !yield(line, nil) {
					return
				}
			}
		}
	}
}
