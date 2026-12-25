// Wrong: goes from the 1st to the 1st with the clock time of start. If the clocks jump on a 1st, the hour is lost for the day that is meant.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	first := start.AddDate(0, 0, 1-start.Day())
	for i := 1; i <= n; i++ {
		month := first.AddDate(0, i, 0)
		last := month.AddDate(0, 1, -1).Day()
		due = append(due, month.AddDate(0, 0, min(start.Day(), last)-1))
	}
	return due
}
