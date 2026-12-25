// Wrong: looks for the text "phone": null, which compact JSON does not have, and also finds it in other objects.

package profilepatch

import (
	"bytes"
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
	next := p
	if p.Goal != nil {
		next.Goal = new(*p.Goal)
	}
	if err := json.Unmarshal(request, &next); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	null := func(name string) bool { return bytes.Contains(request, []byte(`"`+name+`": null`)) }
	if null("phone") {
		next.Phone = ""
	}
	if null("birthday") {
		next.Birthday = time.Time{}
	}
	if null("name") || next.Name == "" {
		return p, errors.New("change the profile: no name")
	}
	return next, nil
}
