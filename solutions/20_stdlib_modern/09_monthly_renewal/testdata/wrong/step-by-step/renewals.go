// Wrong: stops at the end of February and goes on from there, so the 31st has become the 28th for good.

package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	day := start
	for range n {
		next := day.AddDate(0, 1, 0)
		if next.Day() != day.Day() {
			next = next.AddDate(0, 0, -next.Day())
		}
		day = next
		due = append(due, day)
	}
	return due
}
