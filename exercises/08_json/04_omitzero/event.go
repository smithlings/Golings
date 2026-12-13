// I AM NOT DONE

// The ",omitempty" tag option leaves a field out when it is empty: false, 0,
// "", or a nil or empty slice or map. A struct is never "empty", so a zero
// time.Time is still written out, as "0001-01-01T00:00:00Z".
//
// Go 1.24 added ",omitzero": it leaves a field out when it holds the zero
// value of its type, or when its IsZero() method returns true. time.Time has
// IsZero, so omitzero does what you meant.
//
//	Deadline time.Time `json:"deadline,omitzero"`
//
// TODO:
//  1. Run the exercise and look at the starts_at value in the failure.
//  2. Change the tag on StartsAt so an unset time is left out.
package event

import (
	"encoding/json"
	"time"
)

type Event struct {
	Name     string    `json:"name"`
	StartsAt time.Time `json:"starts_at,omitempty"`
	Tags     []string  `json:"tags,omitempty"`
}

func Encode(e Event) (string, error) {
	data, err := json.Marshal(e)
	return string(data), err
}
