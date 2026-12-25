// Wrong: More is made for the inside of an array: it says false when a } or ] comes next.

package profilepatch

import (
	"bytes"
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

// Field is one field of a request. It knows whether the request has it.
type Field[T any] struct {
	Sent  bool
	Value T // the zero value after null
}

// UnmarshalJSON is called for a value and for null, and not for a field that is left out.
func (f *Field[T]) UnmarshalJSON(data []byte) error {
	f.Sent = true
	return json.Unmarshal(data, &f.Value)
}

// Or returns the value from the request, or old when the request does not have the field.
func (f Field[T]) Or(old T) T {
	if f.Sent {
		return f.Value
	}
	return old
}

// Patch returns p with the changes from the request.
func Patch(p Profile, request []byte) (Profile, error) {
	var changes struct {
		Name     Field[string]    `json:"name"`
		Phone    Field[string]    `json:"phone"`
		Goal     Field[*int]      `json:"goal"`
		Birthday Field[time.Time] `json:"birthday"`
	}
	dec := json.NewDecoder(bytes.NewReader(request))
	if err := dec.Decode(&changes); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	if dec.More() {
		return p, fmt.Errorf("change the profile: %w", errors.New("more text behind the JSON"))
	}
	if changes.Name.Sent && changes.Name.Value == "" {
		return p, errors.New("change the profile: a member needs a name")
	}
	p.Name = changes.Name.Or(p.Name)
	p.Phone = changes.Phone.Or(p.Phone)
	p.Goal = changes.Goal.Or(p.Goal)
	p.Birthday = changes.Birthday.Or(p.Birthday)
	return p, nil
}
