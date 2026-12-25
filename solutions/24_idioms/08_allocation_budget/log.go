// Every allocation is work for the garbage collector. Most code can ignore
// that. A function that runs for each request cannot always, and this one
// showed up in the memory profile of a busy server: it builds one log line
// out of many small strings that nobody needs a moment later.
//
// You do not have to guess where they come from. go test -bench . -benchmem
// counts the allocations, and go build -gcflags=-m lists the values that
// "escape to heap". The chapter README shows both. Two facts help here:
//
//   - Several packages have functions that append to a slice you already
//     have, as in b = strconv.AppendBool(b, ok).
//   - The io.Writer contract says that Write must not keep the slice it is
//     given. So a caller may use that slice again. Nobody else promised that.
//
// Done when:
//
//   - Write, on a Log from New, makes at most 3 allocations for an ordinary
//     Entry.
//   - It still writes the same line, with one call to the writer, also when
//     many goroutines call it at once.
//   - Slowest still returns the line of the slowest Entry so far.
//   - A line that Slowest has returned never changes afterwards.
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
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = appendEntry(l.buf[:0], e)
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
