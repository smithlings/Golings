// Wrong: builds the day anew and forgets the clock time and the Location.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	for i := 1; i <= n; i++ {
		last := time.Date(start.Year(), start.Month()+time.Month(i)+1, 0, 0, 0, 0, 0, time.UTC)
		due = append(due, last.AddDate(0, 0, min(start.Day(), last.Day())-last.Day()))
	}
	return due
}
