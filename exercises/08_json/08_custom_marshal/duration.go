// I AM NOT DONE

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
