package reminder

import "time"

// next returns the first moment after now at which c wants to be reminded.
func next(now time.Time, c Customer) time.Time {
	now = now.In(c.Zone)
	for day := now.Day(); ; day++ { // time.Date counts on into the next month
		at := time.Date(now.Year(), now.Month(), day, c.Hour, c.Minute, 0, 0, c.Zone)
		if at.After(now) {
			return at
		}
	}
}
