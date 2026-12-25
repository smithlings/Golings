// Sound: gives the meter and the kind types of their own and tells the library their rules.

package schemafromstruct

import (
	"encoding/json"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
)

// Reading is what somebody read from a water meter.
type Reading struct {
	Meter string
	Kind  string
	Value int
	Note  string
}

type meter string

type kind string

// wire is a Reading as it arrives.
type wire struct {
	Meter meter  `json:"meter" jsonschema:"the number on the lid of the meter"`
	Kind  kind   `json:"kind" jsonschema:"the water that runs through the meter"`
	Value int    `json:"value" jsonschema:"cubic metres, without the red digits"`
	Note  string `json:"note,omitempty" jsonschema:"anything that we should know"`
}

// Rules returns what the JSON of a Reading has to look like.
func Rules() (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[wire](&jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[meter](): {Type: "string", Pattern: `^W-[0-9]{6}$`},
		reflect.TypeFor[kind]():  {Type: "string", Enum: []any{"cold", "hot"}},
	}})
	if err != nil {
		return nil, err
	}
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
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return Reading{}, err
	}
	if err := checker.Validate(value); err != nil {
		return Reading{}, err
	}
	var r wire
	if err := json.Unmarshal(data, &r); err != nil {
		return Reading{}, err
	}
	return Reading{string(r.Meter), string(r.Kind), r.Value, r.Note}, nil
}
