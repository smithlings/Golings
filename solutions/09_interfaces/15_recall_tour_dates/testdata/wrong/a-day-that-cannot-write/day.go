// Wrong: Concert is written field by field, but a day is an empty object now

package concerts

import (
	"fmt"
	"time"
)

const layout = "2006-01-02"

// Day is a day in the calendar, without a time.
type Day struct {
	t time.Time
}

// ParseDay reads a day such as 2026-05-01.
func ParseDay(s string) (Day, error) {
	t, err := time.Parse(layout, s)
	if err != nil {
		return Day{}, fmt.Errorf("day %q: %w", s, err)
	}
	return Day{t}, nil
}

// Before reports whether d is earlier than other.
func (d Day) Before(other Day) bool { return d.t.Before(other.t) }
