// A type controls its own JSON by having these methods:
//
//	MarshalJSON() ([]byte, error)    // json.Marshaler
//	UnmarshalJSON(data []byte) error // json.Unmarshaler
//
// UnmarshalJSON must have a pointer receiver, since it changes the value.
// Let encoding/json handle the raw part: unmarshal data into a plain string
// first, then convert it. For example a Celsius type
// stored as "21.5C" would unmarshal into a string, trim the C and parse.
//
// time.Duration encodes as a bare number of nanoseconds, which is hard to
// read. Duration here encodes as "1h30m0s", but it cannot decode yet.
//
// TODO:
//  1. Add UnmarshalJSON on *Duration: decode the JSON string, then parse it
//     with time.ParseDuration.
//  2. Return the parse error for text like "soon".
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
