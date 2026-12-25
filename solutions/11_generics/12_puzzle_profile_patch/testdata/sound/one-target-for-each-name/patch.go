// Sound: a map of raw pieces, and next to it a map that says where each name goes.

package profilepatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Profile struct {
	Name     string    `json:"name"`
	Phone    string    `json:"phone"`
	Goal     *int      `json:"goal"`
	Birthday time.Time `json:"birthday"`
}

func Patch(p Profile, request []byte) (Profile, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(request, &raw); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	next := p
	for name, target := range map[string]any{"name": &next.Name, "phone": &next.Phone, "goal": &next.Goal, "birthday": &next.Birthday} {
		value, ok := raw[name]
		if !ok {
			continue
		}
		switch target := target.(type) {
		case *string:
			*target = ""
		case **int:
			*target = nil
		case *time.Time:
			*target = time.Time{}
		}
		if err := json.Unmarshal(value, target); err != nil {
			return p, fmt.Errorf("change the profile: %s: %w", name, err)
		}
	}
	if next.Name == "" {
		return p, errors.New("change the profile: no name")
	}
	return next, nil
}
