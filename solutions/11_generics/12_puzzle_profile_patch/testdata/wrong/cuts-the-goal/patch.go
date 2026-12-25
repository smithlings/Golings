// Wrong: decodes into a map of any and cuts a goal of 4.5 down to 4.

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
	var in map[string]any
	if err := json.Unmarshal(request, &in); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	next := p
	for name, value := range in {
		ok := true
		switch name {
		case "name":
			next.Name, ok = value.(string)
		case "phone":
			next.Phone, ok = value.(string)
			ok = ok || value == nil
		case "goal":
			next.Goal = nil
			if value != nil {
				var f float64
				f, ok = value.(float64)
				next.Goal = new(int(f))
			}
		case "birthday":
			next.Birthday = time.Time{}
			if value != nil {
				var s string
				if s, ok = value.(string); ok {
					var err error
					next.Birthday, err = time.Parse(time.RFC3339, s)
					ok = err == nil
				}
			}
		}
		if !ok {
			return p, fmt.Errorf("change the profile: %s has the wrong type", name)
		}
	}
	if next.Name == "" {
		return p, errors.New("change the profile: no name")
	}
	return next, nil
}
