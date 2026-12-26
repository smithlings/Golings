// Wrong: counts from start each time, and 31 February still becomes 3 March.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	for i := 1; i <= n; i++ {
		due = append(due, start.AddDate(0, i, 0))
	}
	return due
}
