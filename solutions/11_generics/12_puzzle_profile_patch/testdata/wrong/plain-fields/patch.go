// Wrong: a field that is left out looks like an empty one, so {} empties the profile.

package profilepatch

import (
	"encoding/json"
	"fmt"
	"time"
)

// Profile is what the club knows about a member.
type Profile struct {
	Name     string    `json:"name"`
	Phone    string    `json:"phone"`    // "" when we have none
	Goal     *int      `json:"goal"`     // kilometres a week, nil without a goal; 0 is a week off
	Birthday time.Time `json:"birthday"` // the zero time when we do not know it
}

// Patch returns p with the changes from the request.
func Patch(p Profile, request []byte) (Profile, error) {
	var c struct {
		Name     string
		Phone    string
		Goal     *int
		Birthday time.Time
	}
	if err := json.Unmarshal(request, &c); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	if c.Name != "" {
		p.Name = c.Name
	}
	p.Phone, p.Goal, p.Birthday = c.Phone, c.Goal, c.Birthday
	return p, nil
}
