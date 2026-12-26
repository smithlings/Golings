// I AM NOT DONE

// The ",omitempty" tag option leaves a field out when it is empty: false, 0,
// "", or a nil or empty slice or map. A struct is never "empty", so a zero
// time.Time is still written out, as "0001-01-01T00:00:00Z".
//
// Later Go releases added another tag option for exactly this case. Look it up with
// `go doc encoding/json.Marshal`.
//
// Run the exercise and look at the starts_at value in the failure.
//
// Done when: Encode leaves "starts_at" out of an Event whose StartsAt is
// unset, and writes it when it is set.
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
