// Sound: a heap has the next line of each log, which is faster with thousands of logs.

package mergedlogs

import (
	"container/heap"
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

type head struct {
	line Line
	log  int
}
type heads []head

func (h heads) Len() int { return len(h) }
func (h heads) Less(i, j int) bool {
	if c := h[i].line.At.Compare(h[j].line.At); c != 0 {
		return c < 0
	}
	return h[i].log < h[j].log
}
func (h heads) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *heads) Push(x any)   { *h = append(*h, x.(head)) }
func (h *heads) Pop() any {
	x := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return x
}

func Merge(logs []Log) iter.Seq2[Line, error] {
	return func(yield func(Line, error) bool) {
		h := heads{}
		ask := func(i int) bool {
			line, err := logs[i].Next()
			if errors.Is(err, io.EOF) {
				return true
			}
			if err != nil {
				yield(Line{}, fmt.Errorf("log %d: %w", i+1, err))
				return false
			}
			heap.Push(&h, head{line, i})
			return true
		}
		for i := range logs {
			if !ask(i) {
				return
			}
		}
		for h.Len() > 0 {
			first := heap.Pop(&h).(head)
			if !yield(first.line, nil) || !ask(first.log) {
				return
			}
		}
	}
}
