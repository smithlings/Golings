// I AM NOT DONE

// The app of a running club sends only what a member has changed. One member wanted his phone
// number gone. The app sent {"phone": null}, the server said that all is well, and the
// number is still there.
//
// This is a puzzle. Fill in PREDICT.md first. The first failing test is the next small step.
//
// Done when: Patch(p, request) returns the Profile p with the changes from the request.
//
//   - A field that the request does not have stays as it is. The app writes the names of the
//     fields in lower case, as below. A request of just null has no fields.
//   - A field with a value gets that value, also when it is 0 or "".
//   - A field with null is cleared: Phone becomes "", Goal becomes nil, and Birthday the zero
//     time.
//   - Everybody has a Name. A request with null or "" for it is an error.
//   - Fields that a Profile does not have are ignored, because newer apps send more.
//   - When the request is not JSON, has more text behind the JSON, or has a value of the
//     wrong type, such as 4.5 for Goal, Patch returns p as it was, and an error.
//   - The caller compares the old Profile with the new one, so nothing that p points to
//     changes.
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
