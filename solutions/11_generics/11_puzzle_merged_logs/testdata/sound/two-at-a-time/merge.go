// Sound: merges two logs into one with iter.Pull, and that one with the third.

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

type result struct {
	line Line
	err  error
}

func one(i int, l Log) iter.Seq[result] {
	return func(yield func(result) bool) {
		for {
			line, err := l.Next()
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				yield(result{err: fmt.Errorf("log %d: %w", i+1, err)})
				return
			}
			if !yield(result{line: line}) {
				return
			}
		}
	}
}

func two(a, b iter.Seq[result]) iter.Seq[result] {
	return func(yield func(result) bool) {
		na, sa := iter.Pull(a)
		nb, sb := iter.Pull(b)
		defer sa()
		defer sb()
		x, okx := na()
		if okx && x.err != nil {
			yield(x)
			return
		}
		y, oky := nb()
		for okx || oky {
			if oky && y.err != nil {
				yield(y)
				return
			}
			if okx && x.err != nil {
				yield(x)
				return
			}
			if okx && (!oky || !y.line.At.Before(x.line.At)) {
				if !yield(x) {
					return
				}
				x, okx = na()
			} else {
				if !yield(y) {
					return
				}
				y, oky = nb()
			}
		}
	}
}

func Merge(logs []Log) iter.Seq2[Line, error] {
	all := iter.Seq[result](func(func(result) bool) {})
	for i, l := range logs {
		all = two(all, one(i, l))
	}
	return func(yield func(Line, error) bool) {
		for r := range all {
			if !yield(r.line, r.err) {
				return
			}
		}
	}
}
