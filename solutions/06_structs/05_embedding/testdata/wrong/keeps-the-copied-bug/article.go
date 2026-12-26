// Wrong: Comment embeds Timestamps, and its own Touch still wins.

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
	a.Timestamps.Touch(now)
	a.Revision++
}

type Comment struct {
	Timestamps
	Text string
}

func (c *Comment) Touch(now time.Time) {
	c.Created = now
	c.Updated = now
}
