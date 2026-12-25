// Wrong: remembers the day and does not ring twice. The dangerous half is gone, but the one ring that is left comes at eight.

package reminder

import "time"

// next returns the first moment after now at which c wants to be reminded.
func next(now time.Time, c Customer) time.Time {
	now = now.In(c.Zone)
	today := time.Date(now.Year(), now.Month(), now.Day(), c.Hour, c.Minute, 0, 0, c.Zone)
	if today.After(now) {
		return today
	}
	return today.Add(24 * time.Hour)
}
