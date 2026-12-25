// Wrong: checks the length of the note with an if, so the schema does not have the rule.

package schemafromstruct

import (
	"encoding/json"
	"errors"
	"unicode/utf8"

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
	return schema, nil
}

// Parse reads one reading from JSON and checks it with rules.
func Parse(data []byte, rules *jsonschema.Schema) (Reading, error) {
	checker, err := rules.Resolve(nil)
	if err != nil {
		return Reading{}, err
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return Reading{}, err
	}
	if err := checker.Validate(value); err != nil {
		return Reading{}, err
	}
	var r Reading
	if err := json.Unmarshal(data, &r); err != nil {
		return Reading{}, err
	}
	if utf8.RuneCountInString(r.Note) > 200 {
		return Reading{}, errors.New("note has more than 200 characters")
	}
	return r, nil
}
