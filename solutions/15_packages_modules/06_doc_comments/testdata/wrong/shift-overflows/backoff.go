// Wrong: Base<<attempt overflows before min sees it, so Delay(40) is negative.

package backoff

import "time"

// Delay returns how long to wait before retry number attempt (counting from
// 0): 100ms, 200ms, 400ms and so on, doubling each time.
// There is no ceiling, and from attempt 37 on the result overflows. Use a
// Policy where attempts can go that high.
func Delay(attempt int) time.Duration {
	return 100 * time.Millisecond << attempt
}

// Policy is a doubling backoff with a ceiling.
type Policy struct {
	Base time.Duration
	Max  time.Duration
}

// Delay returns the wait before retry number attempt, never more than p.Max.
func (p Policy) Delay(attempt int) time.Duration {
	return min(p.Base<<attempt, p.Max)
}
