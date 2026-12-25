// Wrong: the fields of the outer type hide the promoted ones, and only the inner ones are set.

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
	Created  time.Time
	Updated  time.Time
	Title    string
	Revision int
}

// Touch records a change to the article, which makes a new revision.
func (a *Article) Touch(now time.Time) {
	a.Timestamps.Touch(now)
	a.Revision++
}

type Comment struct {
	Timestamps
	Text string
}
