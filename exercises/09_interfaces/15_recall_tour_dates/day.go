package concerts

import (
	"encoding/json"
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

// MarshalJSON writes the day as text.
func (d Day) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.t.Format(layout))
}

// UnmarshalJSON reads what MarshalJSON writes.
func (d *Day) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	day, err := ParseDay(s)
	if err != nil {
		return err
	}
	*d = day
	return nil
}
