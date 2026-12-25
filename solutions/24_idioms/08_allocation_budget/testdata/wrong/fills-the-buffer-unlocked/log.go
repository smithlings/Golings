// Wrong: the line is built before the lock, so two goroutines write into one buffer.

package allocationbudget

import (
	"bytes"
	"io"
	"strconv"
	"sync"
	"time"
)

// Entry is one request the server has answered.
type Entry struct {
	At     time.Time
	Method string
	Path   string
	Status int
	Took   time.Duration
}

// Log writes one line per Entry and remembers the slowest one.
type Log struct {
	mu      sync.Mutex
	w       io.Writer
	buf     []byte // the current line, used again for the next one
	took    time.Duration
	slowest []byte
}

func New(w io.Writer) *Log {
	return &Log{w: w}
}

// Write writes e as one line.
func (l *Log) Write(e Entry) error {
	l.buf = appendEntry(l.buf[:0], e)
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Took > l.took {
		l.took = e.Took
		l.slowest = bytes.Clone(l.buf)
	}
	_, err := l.w.Write(l.buf)
	return err
}

// Slowest returns the line of the slowest Entry so far, or nil.
func (l *Log) Slowest() []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.slowest
}

func appendEntry(b []byte, e Entry) []byte {
	b = append(b, "time="...)
	b = e.At.UTC().AppendFormat(b, time.RFC3339)
	b = append(b, " method="...)
	b = append(b, e.Method...)
	b = append(b, " path="...)
	b = strconv.AppendQuote(b, e.Path)
	b = append(b, " status="...)
	b = strconv.AppendInt(b, int64(e.Status), 10)
	b = append(b, " ms="...)
	b = strconv.AppendInt(b, e.Took.Milliseconds(), 10)
	return append(b, '\n')
}
