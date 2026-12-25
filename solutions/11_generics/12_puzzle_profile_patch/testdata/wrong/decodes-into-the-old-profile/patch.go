// Wrong: null does nothing to a string or a time, and the goal is written through the old pointer.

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
	if err := json.Unmarshal(request, &p); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	return p, nil
}
