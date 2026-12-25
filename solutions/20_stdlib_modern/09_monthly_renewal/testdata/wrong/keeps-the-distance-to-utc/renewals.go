// Wrong: takes the distance to UTC of start and not its Location. In summer that distance is another one.

package renewal

import "time"

func Renewals(start time.Time, n int) []time.Time {
	due := make([]time.Time, 0, n)
	y, m, d := start.Date()
	name, offset := start.Zone()
	zone := time.FixedZone(name, offset)
	for i := range n {
		last := time.Date(y, m+time.Month(i)+2, 0, 0, 0, 0, 0, time.UTC).Day()
		due = append(due, time.Date(y, m+time.Month(i)+1, min(d, last), start.Hour(), start.Minute(), start.Second(), 0, zone))
	}
	return due
}
