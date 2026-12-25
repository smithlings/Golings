// Sound: decodes twice, once to see which keys are there, and into a goal of its own.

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
	old := p
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(request, &keys); err != nil {
		return old, fmt.Errorf("change the profile: %w", err)
	}
	if p.Goal != nil {
		goal := *p.Goal
		p.Goal = &goal
	}
	if err := json.Unmarshal(request, &p); err != nil {
		return old, fmt.Errorf("change the profile: %w", err)
	}
	if string(keys["phone"]) == "null" {
		p.Phone = ""
	}
	if string(keys["birthday"]) == "null" {
		p.Birthday = time.Time{}
	}
	if string(keys["name"]) == "null" || keys["name"] != nil && p.Name == "" {
		return old, errors.New("change the profile: a member needs a name")
	}
	return p, nil
}
