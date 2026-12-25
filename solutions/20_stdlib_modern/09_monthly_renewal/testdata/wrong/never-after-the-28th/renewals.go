// Wrong: every month has a 28th, so it takes that one. The payment in March is then three days early.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	first := start.AddDate(0, 0, min(start.Day(), 28)-start.Day())
	for i := 1; i <= n; i++ {
		due = append(due, first.AddDate(0, i, 0))
	}
	return due
}
