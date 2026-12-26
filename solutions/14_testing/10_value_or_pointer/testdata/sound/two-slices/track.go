// Sound: one slice for X and one for Y, without a Point for each line in memory.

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
	xs, ys []float64
}

func Read(lines []string) (*Track, error) {
	t := &Track{}
	for i, line := range lines {
		p, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		t.Add(p)
	}
	return t, nil
}

func parse(line string) (Point, error) {
	first, second, _ := strings.Cut(line, ",")
	x, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return Point{}, err
	}
	y, err := strconv.ParseFloat(second, 64)
	if err != nil {
		return Point{}, err
	}
	return Point{x, y}, nil
}

func (t *Track) Add(p Point) {
	t.xs, t.ys = append(t.xs, p.X), append(t.ys, p.Y)
}

func (t *Track) Len() int { return len(t.xs) }

func (t *Track) Length() float64 {
	sum := 0.0
	for i := 1; i < len(t.xs); i++ {
		d := delta(Point{t.xs[i-1], t.ys[i-1]}, Point{t.xs[i], t.ys[i]})
		sum += math.Hypot(d.X, d.Y)
	}
	return sum
}

// delta is the step from a to b.
func delta(a, b Point) Point {
	return Point{b.X - a.X, b.Y - a.Y}
}
