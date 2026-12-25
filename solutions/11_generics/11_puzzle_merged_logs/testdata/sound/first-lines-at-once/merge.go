// Sound: asks all logs for their first line at the same time, so ten slow logs cost one wait.

package mergedlogs

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"sync"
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
			number int
			line   Line
			log    Log
		}
		var heads []head
		type first struct {
			line Line
			err  error
		}
		firsts := make([]first, len(logs))
		var wg sync.WaitGroup
		for i, l := range logs {
			wg.Go(func() { firsts[i].line, firsts[i].err = l.Next() })
		}
		wg.Wait()
		for i, l := range logs {
			line, err := firsts[i].line, firsts[i].err
			if errors.Is(err, io.EOF) {
				continue
			}
			if err != nil {
				yield(Line{}, fmt.Errorf("log %d: %w", i+1, err))
				return
			}
			heads = append(heads, head{i + 1, line, l})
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
				yield(Line{}, fmt.Errorf("log %d: %w", heads[first].number, err))
				return
			}
			heads[first].line = line
		}
	}
}
