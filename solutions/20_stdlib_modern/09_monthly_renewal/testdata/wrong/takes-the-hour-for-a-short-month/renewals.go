// Wrong: AddDate, and then a look whether the day is still the same. When the clocks jump at midnight, the day is another one too, and a whole month is lost.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	for i := 1; i <= n; i++ {
		day := start.AddDate(0, i, 0) // always from start, which has the right day
		if day.Day() != start.Day() { // the month was too short, and day is in the next one
			day = day.AddDate(0, 0, -day.Day()) // day 0 is the last one of the month before
		}
		due = append(due, day)
	}
	return due
}
