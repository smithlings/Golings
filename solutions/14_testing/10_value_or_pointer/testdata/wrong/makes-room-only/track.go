// Wrong: the list has its full length from the start, and each point is still on its own.

package valueorpointer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Point is a place in metres from the start.
type Point struct{ X, Y float64 }

// Track is the way of one run.
type Track struct {
	points []*Point
}

func Read(lines []string) (*Track, error) {
	t := &Track{points: make([]*Point, 0, len(lines))}
	for i, line := range lines {
		p, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		t.points = append(t.points, p)
	}
	return t, nil
}

func parse(line string) (*Point, error) {
	first, second, _ := strings.Cut(line, ",")
	x, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return nil, err
	}
	y, err := strconv.ParseFloat(second, 64)
	if err != nil {
		return nil, err
	}
	return &Point{x, y}, nil
}

func (t *Track) Add(p Point) {
	t.points = append(t.points, &p)
}

func (t *Track) Len() int { return len(t.points) }

func (t *Track) Length() float64 {
	sum := 0.0
	for i := 1; i < len(t.points); i++ {
		d := delta(t.points[i-1], t.points[i])
		sum += math.Hypot(d.X, d.Y)
	}
	return sum
}

// delta is the step from a to b.
func delta(a, b *Point) *Point {
	return &Point{b.X - a.X, b.Y - a.Y}
}
