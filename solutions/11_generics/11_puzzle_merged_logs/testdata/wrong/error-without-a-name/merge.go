// Wrong: nobody learns which log failed.

package mergedlogs

import (
	"errors"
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
			line Line
			log  Log
		}
		var heads []head
		for _, l := range logs {
			line, err := l.Next()
			if errors.Is(err, io.EOF) {
				continue
			}
			if err != nil {
				yield(Line{}, err)
				return
			}
			heads = append(heads, head{line, l})
		}
		for len(heads) > 0 {
			first := 0
			for i := range heads {
				if heads[i].line.At.Before(heads[first].line.At) {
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
				yield(Line{}, err)
				return
			}
			heads[first].line = line
		}
	}
}
