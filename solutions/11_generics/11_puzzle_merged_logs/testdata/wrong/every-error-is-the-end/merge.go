// Wrong: the log that broke is missing from now on, and nobody hears of it.

package mergedlogs

import (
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
					if err != nil {
						ended[i] = true
						continue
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
