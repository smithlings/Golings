// Wrong: the patch for this ticket: an hour less on the last Sunday in March. October is still wrong, and so is every customer in another country.

package reminder

import "time"

// next returns the first moment after now at which c wants to be reminded.
func next(now time.Time, c Customer) time.Time {
	now = now.In(c.Zone)
	today := time.Date(now.Year(), now.Month(), now.Day(), c.Hour, c.Minute, 0, 0, c.Zone)
	if today.After(now) {
		return today
	}
	tomorrow := today.Add(24 * time.Hour)
	if tomorrow.Month() == time.March && tomorrow.Weekday() == time.Sunday && tomorrow.Day() > 24 {
		return tomorrow.Add(-time.Hour)
	}
	return tomorrow
}
