// Wrong: null and left out are both nil.

package profilepatch

import (
	"encoding/json"
	"errors"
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
		Name     *string
		Phone    *string
		Goal     *int
		Birthday *time.Time
	}
	if err := json.Unmarshal(request, &c); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	if c.Name != nil && *c.Name == "" {
		return p, errors.New("a member needs a name")
	}
	if c.Name != nil {
		p.Name = *c.Name
	}
	if c.Phone != nil {
		p.Phone = *c.Phone
	}
	if c.Goal != nil {
		p.Goal = c.Goal
	}
	if c.Birthday != nil {
		p.Birthday = *c.Birthday
	}
	return p, nil
}
