// A running watch writes one line for each second, and the app reads them into a Track. Long
// runs make the app stutter, because the garbage collector has so many small pieces to look
// after. Somebody had written pointers everywhere, "because copying is slow". Fill in
// PREDICT.md first.
//
// A value that lives only as long as the call can stay on the stack, and costs no
// allocation. A value that somebody still needs afterwards may have to go to the heap, and
// that is one allocation. The compiler decides, and tells you when you ask:
//
//	go build -gcflags=-m ./exercises/14_testing/10_value_or_pointer
//
// "escapes to heap" is an allocation. After "inlining call to" the function's code stands in
// the caller, and there the answer can be another one.
//
// Done when:
//
//   - Read turns lines such as "12.5,-3" into a Track. A line that is not two numbers is
//     an error, with the number of the line in it, counted from 1.
//   - Read needs about as many allocations for 10,000 lines as for 100.
//   - Add puts one more Point at the end, Len counts the points, and Length adds up the
//     distances from each point to the next. Length makes no allocation.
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
	points []Point
}

func Read(lines []string) (*Track, error) {
	t := &Track{points: make([]Point, 0, len(lines))}
	for i, line := range lines {
		p, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		t.points = append(t.points, p)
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
	t.points = append(t.points, p)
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
func delta(a, b Point) Point {
	return Point{b.X - a.X, b.Y - a.Y}
}
