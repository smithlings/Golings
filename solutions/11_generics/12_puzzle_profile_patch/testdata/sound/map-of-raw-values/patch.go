// Sound: the request goes into a map of json.RawMessage first, and each field is read from there.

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

func set[T any](err *error, m map[string]json.RawMessage, key string, field *T) {
	raw, ok := m[key]
	if !ok || *err != nil {
		return
	}
	var v T
	if *err = json.Unmarshal(raw, &v); *err == nil {
		*field = v
	}
}

func Patch(p Profile, request []byte) (Profile, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(request, &m); err != nil {
		return p, fmt.Errorf("change the profile: %w", err)
	}
	n := p
	var err error
	set(&err, m, "name", &n.Name)
	set(&err, m, "phone", &n.Phone)
	set(&err, m, "goal", &n.Goal)
	set(&err, m, "birthday", &n.Birthday)
	if _, sent := m["name"]; err == nil && sent && n.Name == "" {
		err = errors.New("a member needs a name")
	}
	if err != nil {
		return p, err
	}
	return n, nil
}
