// Sound: finds the day with the calendar of UTC, where no clock ever jumps, and only then adds the clock and the place.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	first := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
	for i := 1; i <= n; i++ {
		month := first.AddDate(0, i, 0)
		last := month.AddDate(0, 1, -1)
		day := month.AddDate(0, 0, start.Day()-1)
		if day.After(last) {
			day = last
		}
		due = append(due, time.Date(day.Year(), day.Month(), day.Day(),
			start.Hour(), start.Minute(), start.Second(), start.Nanosecond(), start.Location()))
	}
	return due
}
