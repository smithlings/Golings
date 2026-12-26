// Wrong: a log from another time zone lands in the wrong place.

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
		type head struct {
			line   Line
			log    Log
			number int
		}
		var heads []head
		for i, l := range logs {
			line, err := l.Next()
			if errors.Is(err, io.EOF) {
				continue
			}
			if err != nil {
				yield(Line{}, fmt.Errorf("log %d: %w", i+1, err))
				return
			}
			heads = append(heads, head{line, l, i + 1})
		}
		for len(heads) > 0 {
			first := 0
			for i := range heads {
				if heads[i].line.At.Format(time.RFC3339Nano) < heads[first].line.At.Format(time.RFC3339Nano) {
					first = i
				}
			}
			if !yield(heads[first].line, nil) {
				return
			}
			line, err := heads[first].log.Next()
			if errors.Is(err, io.EOF) {
				heads = append(heads[:first], heads[first+1:]...)
				continue
			}
			if err != nil {
				yield(Line{}, fmt.Errorf("log %d: %w", heads[first].number, err))
				return
			}
			heads[first].line = line
		}
	}
}
