// Wrong: a line without a time is taken for the end, and all after it are lost.

package mergedlogs

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"time"
)

type Line struct {
	At   time.Time
	Text string
}

type Log interface {
	Next() (Line, error)
}

func Merge(logs []Log) iter.Seq2[Line, error] {
	return func(yield func(Line, error) bool) {
		heads := make([]Line, len(logs))
		next := func(i int) error {
			line, err := logs[i].Next()
			if errors.Is(err, io.EOF) {
				line, err = Line{}, nil
			}
			heads[i] = line
			if err != nil {
				return fmt.Errorf("log %d: %w", i+1, err)
			}
			return nil
		}
		for i := range logs {
			if err := next(i); err != nil {
				yield(Line{}, err)
				return
			}
		}
		for {
			first := -1
			for i, h := range heads {
				if !h.At.IsZero() && (first < 0 || h.At.Before(heads[first].At)) {
					first = i
				}
			}
			if first < 0 || !yield(heads[first], nil) {
				return
			}
			if err := next(first); err != nil {
				yield(Line{}, err)
				return
			}
		}
	}
}
