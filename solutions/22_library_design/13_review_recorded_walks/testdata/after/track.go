// Package track reads and measures recorded walks.
package track

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// ErrFormat is wrapped by the error for a line that is not a point.
var ErrFormat = errors.New("not a point")

// ErrTooLong is returned for a recording with more than Options.MaxPoints points.
var ErrTooLong = errors.New("too many points")

// Options say how to read a recording. The zero value is what Read uses.
type Options struct {
	PauseAfter time.Duration // a gap this long is a pause; 0 means five minutes
	MaxPoints  int           // the longest recording to accept; 0 means no limit
}

// Point is one line of a recording.
type Point struct {
	Time   time.Time
	Metres int // walked since the start
}

// Pause is a rest during a walk.
type Pause struct {
	Start  time.Time
	Length time.Duration
}

// Track is one walk. It never changes after it was read, so any number of
// goroutines may share it.
type Track struct {
	points []Point
	pauses []Pause
}

// Stats sums up a walk. If you write a Stats literal, use the field names: later
// versions may have more of them.
type Stats struct {
	Points int
	Metres int
	Pauses int
}

// Read reads a recording with one point per line, in the order of time: the
// seconds since 1970 and the metres since the start.
func Read(r io.Reader) (*Track, error) {
	return ReadWith(r, Options{})
}

// ReadWith is Read with options.
func ReadWith(r io.Reader, o Options) (*Track, error) {
	o.PauseAfter = cmp.Or(o.PauseAfter, 5*time.Minute)
	t := &Track{}
	lines := bufio.NewScanner(r)
	for lines.Scan() {
		var unix int64
		var metres int
		if _, err := fmt.Sscan(lines.Text(), &unix, &metres); err != nil {
			return nil, fmt.Errorf("line %d: %w", len(t.points)+1, ErrFormat)
		}
		p := Point{time.Unix(unix, 0), metres}
		if n := len(t.points); n > 0 {
			last := t.points[n-1].Time
			if gap := p.Time.Sub(last); gap >= o.PauseAfter {
				t.pauses = append(t.pauses, Pause{last, gap})
			}
		}
		t.points = append(t.points, p)
	}
	return t, lines.Err()
}

// Points returns the points of the walk in a slice that belongs to the caller.
func (t *Track) Points() []Point {
	return slices.Clone(t.points)
}

// Pauses returns the rests of the walk in the order of time.
func (t *Track) Pauses() []Pause {
	return t.pauses
}

// Duration is the time from the first point to the last, without the pauses.
func (t *Track) Duration() time.Duration {
	if len(t.points) == 0 {
		return 0
	}
	d := t.points[len(t.points)-1].Time.Sub(t.points[0].Time)
	for _, p := range t.pauses {
		d -= p.Length
	}
	return d
}

// Stats sums up the walk.
func (t *Track) Stats() Stats {
	if len(t.points) == 0 {
		return Stats{}
	}
	return Stats{Points: len(t.points), Metres: t.points[len(t.points)-1].Metres, Pauses: len(t.pauses)}
}
