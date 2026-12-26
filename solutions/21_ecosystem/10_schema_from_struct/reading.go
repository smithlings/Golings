// Every spring, the water company asks for the number on each water meter. Its app sends the
// readings as JSON, and so do the programs of some landlords, which are written in other
// languages. Whoever writes such a program wants to know the rules before sending anything.
//
// JSON Schema is a format for that: JSON that says what other JSON has to look like. If you
// write one by hand next to your struct and your checks, you have the rules three times, and
// one day they differ. jsonschema-go makes the schema from the struct, and checks with it:
//
//	type Seat struct {
//		Row  int    `json:"row" jsonschema:"counted from the stage"` // a description
//		Name string `json:"name,omitempty"`                          // may be left out
//	}
//	schema, err := jsonschema.For[Seat](nil)     // a *jsonschema.Schema
//	schema.Properties["row"].Maximum = new(40.0) // a rule that no Go type can say
//	checker, err := schema.Resolve(nil)          // a *jsonschema.Resolved
//	err = checker.Validate(value)                // value is JSON in an any, as in 08_json/05
//
// json.Marshal prints the schema. Each rule is a field of it: besides Maximum there are
// Minimum, MaxLength, Enum, for the only values allowed, and Pattern, a regular expression. In
// it, ^ is the start of the text, $ the end and [0-9]{4} four digits. Programs in other
// languages read the pattern too, and JavaScript does not know the \A, \z and [[:digit:]] of
// Go. The struct tag jsonschema holds a description and no rules.
//
// Ask yourself: Which of the rules does the struct give you already?
//
// Done when: Rules is the only place with rules, and Parse and other programs check with them.
//
//   - Parse returns the Reading in the JSON, or an error. If a key is wrong, missing or not
//     known, the error names it. Text after the JSON is an error, too.
//   - Parse follows the rules that it gets, also others than those from Rules: in the next town
//     there are meters for gas, and values up to 5000000.
//   - Rules returns a JSON Schema with the rules of this town. A program that knows nothing but
//     that schema, printed as JSON, accepts and refuses the same JSON as Parse.
//   - meter is W- and then six digits, with nothing before or after. kind is cold or hot.
//     value is a whole number from 0 to 999999. note may be missing, and has at most 200
//     characters. There are no other keys.
//   - Each of the four keys has a description in the schema.
//
// One difference stays: 12.0 is a whole number for JSON Schema, and not for an int in
// encoding/json. Nobody sends that here, and the tests leave it out.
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
	return r, nil
}
