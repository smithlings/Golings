// Wrong: a program that is still running has no last line.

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
		var all []Line
		for _, log := range logs {
			for {
				line, err := log.Next()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					yield(Line{}, err)
					return
				}
				all = append(all, line)
			}
		}
		slices.SortStableFunc(all, func(a, b Line) int { return a.At.Compare(b.At) })
		for _, line := range all {
			if !yield(line, nil) {
				return
			}
		}
	}
}
