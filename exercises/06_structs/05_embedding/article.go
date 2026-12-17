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
// A Cache contains a Mutex and can still reach it as c.Mutex. It is not a
// Mutex: a function that takes a sync.Mutex will not accept a Cache.
//
// Done when: calling Touch on an Article twice leaves Created at the first
// time and Updated at the second, with a.Touch, a.Created and a.Updated
// all reachable directly on the Article.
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
