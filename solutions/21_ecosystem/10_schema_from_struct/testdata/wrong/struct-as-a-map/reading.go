// Wrong: decodes into the struct first, which turns a missing value into 0 before the check.

package schemafromstruct

import (
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
)

// Reading is what somebody read from a water meter.
type Reading struct {
	Meter string `json:"meter" jsonschema:"the number on the lid of the meter"`
	Kind  string `json:"kind" jsonschema:"the water that runs through the meter"`
	Value int    `json:"value" jsonschema:"cubic metres, without the red digits"`
	Note  string `json:"note,omitempty" jsonschema:"anything that we should know"`
}

// Rules returns what the JSON of a Reading has to look like.
func Rules() (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[Reading](nil)
	if err != nil {
		return nil, err
	}
	schema.Properties["meter"].Pattern = `^W-[0-9]{6}$`
	schema.Properties["kind"].Enum = []any{"cold", "hot"}
	schema.Properties["value"].Minimum = new(0.0)
	schema.Properties["value"].Maximum = new(999999.0)
	schema.Properties["note"].MaxLength = new(200)
	return schema, nil
}

// Parse reads one reading from JSON and checks it with rules.
func Parse(data []byte, rules *jsonschema.Schema) (Reading, error) {
	checker, err := rules.Resolve(nil)
	if err != nil {
		return Reading{}, err
	}
	var r Reading
	if err := json.Unmarshal(data, &r); err != nil {
		return Reading{}, err
	}
	again, err := json.Marshal(r)
	if err != nil {
		return Reading{}, err
	}
	var value any
	if err := json.Unmarshal(again, &value); err != nil {
		return Reading{}, err
	}
	if err := checker.Validate(value); err != nil {
		return Reading{}, err
	}
	return r, nil
}
