// I AM NOT DONE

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

import "github.com/google/jsonschema-go/jsonschema"

// TypeOf returns the code of a Go type for schema, such as "[]int".
func TypeOf(schema *jsonschema.Schema) (string, error) {
	return schema.Type, nil
}
