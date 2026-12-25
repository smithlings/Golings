// This exercise comes in two stages. The runner shows the tests of the second one when the
// first ones pass.
//
// The last exercise made an OpenAPI document out of code. This one goes the other way. A town
// publishes such a document for its car parks, and your program calls that API. A generator
// reads the document and writes Go types, so nobody has to type them in. When the API changes,
// you run it again, and the compiler shows each place in your program that no longer fits.
//
//	{ "type": "array", "items": { "type": "integer" } }   gives the text   []int
//
// Real projects use a finished tool, such as oapi-codegen. This one knows only a part of JSON
// Schema: string, integer, number, boolean, array and object. An array here always has items,
// and an object has properties. The name of a property begins with a letter, and then has
// letters, digits, - and _.
//
// Ask yourself: The answer says nothing about free places. How is that different from 0?
//
// Done when: TypeOf returns the code of a Go type for a Schema.
//
//   - JSON that fits the schema goes into the type and comes out the same, also with 0, false
//     and "" in it. JSON with another type in a place does not go in, except null, which
//     encoding/json takes for every type. An integer is an int.
//   - An object is a struct. The property free-places is its field FreePlaces: a capital at the
//     start of each part, without the - or _, and the other letters as they are.
//   - A property that is not in required may be missing, and is then missing again when the
//     value is printed.
//   - Rules that a type cannot say, such as maximum, change nothing.
//   - Any other schema is an error, also deep inside another one, and no guess.
//   - The same schema gives the same text each time.
package stagedtypes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// TypeOf returns the code of a Go type for schema, such as "[]int".
func TypeOf(schema *jsonschema.Schema) (string, error) {
	return components(nil).typeOf(schema)
}

// Package returns a Go file with a type for each schema in the components of an OpenAPI
// document.
func Package(name string, document []byte) ([]byte, error) {
	var doc struct {
		Components struct {
			Schemas components `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(document, &doc); err != nil {
		return nil, fmt.Errorf("read the document: %w", err)
	}
	all := doc.Components.Schemas
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated from an OpenAPI document. DO NOT EDIT.\n\npackage %s\n", name)
	for _, key := range slices.Sorted(maps.Keys(all)) {
		code, err := all.typeOf(all[key])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		fmt.Fprintf(&b, "\ntype %s %s\n", goName(key), code)
	}
	return format.Source(b.Bytes())
}

// components are the schemas that a $ref can name.
type components map[string]*jsonschema.Schema

func (c components) typeOf(schema *jsonschema.Schema) (string, error) {
	if schema.Ref != "" {
		name, ok := strings.CutPrefix(schema.Ref, "#/components/schemas/")
		if !ok || c[name] == nil {
			return "", fmt.Errorf("there is no schema %s", schema.Ref)
		}
		return goName(name), nil
	}
	switch schema.Type {
	case "string":
		return "string", nil
	case "integer":
		return "int", nil
	case "number":
		return "float64", nil
	case "boolean":
		return "bool", nil
	case "array":
		item, err := c.typeOf(schema.Items)
		if err != nil {
			return "", fmt.Errorf("items: %w", err)
		}
		return "[]" + item, nil
	case "object":
		return c.structOf(schema)
	}
	return "", fmt.Errorf("no Go type for the schema %s", schema)
}

func (c components) structOf(schema *jsonschema.Schema) (string, error) {
	var b strings.Builder
	b.WriteString("struct {\n")
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		field, err := c.typeOf(schema.Properties[name])
		if err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		tag := name
		if !slices.Contains(schema.Required, name) {
			// A nil pointer is a missing value, and a pointer to 0 is a 0.
			field, tag = "*"+field, name+",omitempty"
		}
		fmt.Fprintf(&b, "%s %s `json:%q`\n", goName(name), field, tag)
	}
	b.WriteString("}")
	return b.String(), nil
}

// goName makes "FreePlaces" from "free-places".
func goName(name string) string {
	var b strings.Builder
	for part := range strings.FieldsFuncSeq(name, func(r rune) bool { return r == '-' || r == '_' }) {
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}
