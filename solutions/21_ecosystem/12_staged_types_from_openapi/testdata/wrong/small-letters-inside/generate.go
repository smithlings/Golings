// Wrong: makes the rest of each part small, so houseNumber becomes Housenumber.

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
		b.WriteString(strings.ToUpper(part[:1]) + strings.ToLower(part[1:]))
	}
	return b.String()
}
