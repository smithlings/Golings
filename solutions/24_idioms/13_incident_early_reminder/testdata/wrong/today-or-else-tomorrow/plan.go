// Wrong: the usual repair. Where the clocks jump at midnight, time.Date can give the evening before for a time that is missing. That is not after now, and the phone rings without a pause.

package reminder

import "time"

// next returns the first moment after now at which c wants to be reminded.
func next(now time.Time, c Customer) time.Time {
	now = now.In(c.Zone)
	today := time.Date(now.Year(), now.Month(), now.Day(), c.Hour, c.Minute, 0, 0, c.Zone)
	if today.After(now) {
		return today
	}
	return time.Date(now.Year(), now.Month(), now.Day()+1, c.Hour, c.Minute, 0, 0, c.Zone)
}
