// I AM NOT DONE

// Go has no inheritance. It has embedding: a field with a type but no name.
// The embedded type's fields and methods are promoted, so you can use them
// as if they were declared on the outer type.
//
//	type Cache struct {
//		sync.Mutex // embedded: c.Lock() and c.Unlock() both work
//		data       map[string]int
//	}
//
// (A sync.Mutex is a lock. Chapter 12 uses it, and here only its two methods matter.)
//
// A Cache contains a Mutex and can still reach it as c.Mutex. It is not a
// Mutex: a function that takes a sync.Mutex will not accept a Cache.
//
// The outer type can declare a method with the same name as a promoted one.
// Then c.Lock() calls the outer method, and c.Mutex.Lock() still calls the
// inner one.
//
// Here somebody copied the fields and the method of Timestamps into two other
// types, and one of the copies has a bug.
//
// TODO:
//  1. Embed Timestamps in Article and in Comment, and delete the copies.
//  2. One of the two types needs more than the promoted Touch. Decide what is
//     left for its own method to do.
//
// Done when:
//
//   - Article and Comment embed Timestamps, and have no Created or Updated of
//     their own.
//   - After two calls of Touch, on an Article or a Comment, Created is the first
//     time and Updated is the second.
//   - Only the Touch of Timestamps sets Created and Updated.
//   - Each Touch of an Article also adds 1 to its Revision.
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
	Title    string
	Revision int
	Created  time.Time
	Updated  time.Time
}

// Touch records a change to the article, which makes a new revision.
func (a *Article) Touch(now time.Time) {
	if a.Created.IsZero() {
		a.Created = now
	}
	a.Updated = now
	a.Revision++
}

type Comment struct {
	Text    string
	Created time.Time
	Updated time.Time
}

// Touch records a change to the comment.
func (c *Comment) Touch(now time.Time) {
	c.Created = now
	c.Updated = now
}
