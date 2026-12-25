// Wrong: embeds Timestamps, and still has its own copy of what its Touch does.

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
	Timestamps
	Title    string
	Revision int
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
	Timestamps
	Text string
}
