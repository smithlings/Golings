// Wrong: adds 24 hours for each day. The day on which the clocks change has 23 or 25.

package renewal

import "time"

func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	first := start.Add(-time.Duration(start.Day()-1) * 24 * time.Hour) // the first of the month
	for i := 1; i <= n; i++ {
		month := first
		for range i {
			month = month.Add(time.Duration(length(month)) * 24 * time.Hour)
		}
		due = append(due, month.Add(time.Duration(min(start.Day(), length(month))-1)*24*time.Hour))
	}
	return due
}

func length(t time.Time) int { return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day() }
