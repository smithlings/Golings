// Wrong: believes the clue about the move and uses the zone of the server. Now it is wrong for everybody who lives in another one, on every day.

package reminder

import "time"

// next returns the first moment after now at which c wants to be reminded.
func next(now time.Time, c Customer) time.Time {
	now = now.In(time.Local)
	for day := now.Day(); ; day++ { // time.Date counts on into the next month
		at := time.Date(now.Year(), now.Month(), day, c.Hour, c.Minute, 0, 0, time.Local)
		if at.After(now) {
			return at
		}
	}
}
