// Wrong: writes the rules a second time in Parse, next to a good schema.

package schemafromstruct

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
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
	schema.Properties["note"].MaxLength = new(200)
	return schema, nil
}

var meterNumber = regexp.MustCompile(`^W-[0-9]{6}$`)

// Parse reads one reading from JSON and checks it with rules.
func Parse(data []byte, rules *jsonschema.Schema) (Reading, error) {
	var in struct {
		Meter *string `json:"meter"`
		Kind  *string `json:"kind"`
		Value *int    `json:"value"`
		Note  any     `json:"note"`
	}
	in.Note = ""
	var there map[string]any
	if err := json.Unmarshal(data, &there); err != nil {
		return Reading{}, err
	}
	for key := range there {
		if key != "meter" && key != "kind" && key != "value" && key != "note" {
			return Reading{}, fmt.Errorf("nobody knows the key %s", key)
		}
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return Reading{}, err
	}
	note, ok := in.Note.(string)
	switch {
	case in.Meter == nil || !meterNumber.MatchString(*in.Meter):
		return Reading{}, errors.New("meter is not W- and six digits")
	case in.Kind == nil || *in.Kind != "cold" && *in.Kind != "hot":
		return Reading{}, errors.New("kind is not cold or hot")
	case in.Value == nil || *in.Value < 0 || *in.Value > 999999:
		return Reading{}, errors.New("value is not from 0 to 999999")
	case !ok || utf8.RuneCountInString(note) > 200:
		return Reading{}, errors.New("note is not a text of at most 200 characters")
	}
	return Reading{*in.Meter, *in.Kind, *in.Value, note}, nil
}
