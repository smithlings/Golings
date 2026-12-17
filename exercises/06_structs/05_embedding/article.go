// I AM NOT DONE

// Go has no inheritance. It has embedding: a field with a type but no name.
// The embedded type's fields and methods are promoted, so you can use them
// as if they were declared on the outer type.
//
//	type Logger struct{ Prefix string }
//	func (l *Logger) Log(msg string) { ... }
//
//	type Job struct {
//		Logger // embedded: job.Log("x") and job.Prefix both work
//		ID int
//	}
//
// A Job contains a Logger and can still reach it as job.Logger. It is not a
// Logger: a function that takes a Logger will not accept a Job.
//
// TODO:
//  1. Change Article so the test can call a.Touch and read a.Created and
//     a.Updated directly, without duplicating Timestamps' code.
//
// Done when: calling Touch on an Article twice leaves Created at the first
// time and Updated at the second.
package article

import "time"

type Timestamps struct {
	Created time.Time
	Updated time.Time
}

// Touch records now as the update time, and as the creation time if unset.
func (t *Timestamps) Touch(now time.Time) {
	if t.Created.IsZero() {
		t.Created = now
	}
	t.Updated = now
}

type Article struct {
	Title string
}
