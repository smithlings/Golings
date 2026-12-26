// A theatre sells a subscription that is paid once a month. Somebody subscribes on 31
// January, and the page shows on which days the next payments are due.
//
// Read the code below and fill in PREDICT.md first. Then repair it.
//
// Done when: Renewals(start, n) returns the next n payments after start.
//   - There is exactly one in each month that follows, with the same clock time and in
//     the same Location as start. That also holds when the clocks change in between.
//   - It is due on the same day of the month as start. A month without that day has it on
//     its last day.
//   - One short month does not move the payments after it.
//   - If the clocks jump over that time on such a day, the payment is due before or
//     after it, by no more than the jump, and the ones after it are not moved.
package renewal

import "time"

// Renewals returns the days on which the next n payments are due.
func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	for i := 1; i <= n; i++ {
		// Day 0 of the month after it. time.Date also counts on from month 12.
		last := time.Date(start.Year(), start.Month()+time.Month(i+1), 0, 0, 0, 0, 0, time.UTC).Day()
		day := min(start.Day(), last)
		due = append(due, time.Date(start.Year(), start.Month()+time.Month(i), day,
			start.Hour(), start.Minute(), start.Second(), start.Nanosecond(), start.Location()))
	}
	return due
}
