// Package track reads and measures recorded walks.
package track

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// ErrFormat is wrapped by the error for a line that is not a point.
var ErrFormat = errors.New("not a point")

// Point is one line of a recording.
type Point struct {
	Time   time.Time
	Metres int // walked since the start
}

// Track is one walk. It never changes after it was read, so any number of
// goroutines may share it.
type Track struct {
	points []Point
}

// Stats sums up a walk. If you write a Stats literal, use the field names: later
// versions may have more of them.
type Stats struct {
	Points int
	Metres int
}

// Read reads a recording with one point per line, in the order of time: the
// seconds since 1970 and the metres since the start.
func Read(r io.Reader) (*Track, error) {
	t := &Track{}
	lines := bufio.NewScanner(r)
	for lines.Scan() {
		var unix int64
		var metres int
		if _, err := fmt.Sscan(lines.Text(), &unix, &metres); err != nil {
			return nil, fmt.Errorf("line %d: %w", len(t.points)+1, ErrFormat)
		}
		t.points = append(t.points, Point{time.Unix(unix, 0), metres})
	}
	return t, lines.Err()
}

// Points returns the points of the walk in a slice that belongs to the caller.
func (t *Track) Points() []Point {
	return slices.Clone(t.points)
}

// Duration is the time from the first point to the last, with every rest on the
// way. Clubs use it for the results of a race.
func (t *Track) Duration() time.Duration {
	if len(t.points) == 0 {
		return 0
	}
	return t.points[len(t.points)-1].Time.Sub(t.points[0].Time)
}

// Stats sums up the walk.
func (t *Track) Stats() Stats {
	if len(t.points) == 0 {
		return Stats{}
	}
	return Stats{Points: len(t.points), Metres: t.points[len(t.points)-1].Metres}
}
