// A type controls its own JSON by having these methods:
//
//	MarshalJSON() ([]byte, error)    // json.Marshaler
//	UnmarshalJSON(data []byte) error // json.Unmarshaler
//
// time.Duration encodes as a bare number of nanoseconds, which is hard to
// read. Duration here encodes as "1h30m0s", but it cannot decode yet.
// time.ParseDuration reads such a text.
//
// data is the JSON as it was sent, so a text still has its quotes. json.Unmarshal into a
// string removes them.
//
// Done when: a Job's Every (a Duration) decodes from "1h30m", survives a
// json.Marshal and json.Unmarshal round trip, and "soon" is an error.
package duration

import (
	"encoding/json"
	"time"
)

type Duration time.Duration

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(parsed)
	return nil
}
