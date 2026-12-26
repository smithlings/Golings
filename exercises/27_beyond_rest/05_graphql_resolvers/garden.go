// I AM NOT DONE

// In GraphQL the client writes down which fields it wants, and gets those and no
// others. The contract is a schema, here a text in the Go code:
//
//	type Query { book(id: Int!): Book }   # what a client can ask for
//	type Book  { title: String!  subtitle: String  pages(from: Int): [Page!]! }
//
// ! means "never null". For every field there is a method, the resolver, and it runs
// only when somebody asks for that field. Its name is the field's, in capitals or not:
//
//	func (b *bookResolver) Title() string     { return b.title } // String!
//	func (b *bookResolver) Subtitle() *string { return nil }     // String, and there is none
//	func (b *bookResolver) Pages(args struct{ From *int32 }) []*pageResolver { ... }
//
// A resolver can also take a ctx as its first parameter and return an error as its
// second result. Int is an int32 in Go, Float a float64, and Boolean a bool.
//
// The library reads the schema when the program starts. If a method is missing or has
// the wrong type, MustParseSchema panics and says which one. An error that a resolver
// returns costs its field: it becomes null. If the field has a !, the null moves up to
// the object around it, so there one error takes the whole object away.
//
// Ask yourself: Which fields of a plot can be missing, and which cost something to look up?
//
// Done when: Handler serves a Garden with these fields of Plot, next to number:
//
//   - gardener, a text. It is null for a plot that nobody has (Gardener is "").
//   - moisture, a number with a fraction, from the Sensor. If the sensor fails, the
//     other fields of the plot still come. Nobody who does not ask for it waits
//     for a sensor. The Sensor gets the ctx of the request.
//   - crops, a list of Crop that is never null, each with name and ripe, which are
//     never null either. crops(ripe: true) and crops(ripe: false) return only those,
//     and crops alone returns all, in the order of the Plot.
package resolvers

import (
	"context"
	"net/http"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)

const schema = `
	type Query {
		# The plot with this number, or null if there is none.
		plot(number: Int!): Plot
	}

	type Plot {
		number: Int!
	}
`

// Garden is a field with plots that people rent.
type Garden struct {
	Plots  []Plot
	Sensor func(ctx context.Context, number int32) (float64, error) // slow, and often broken
}

// Plot is one piece of the garden.
type Plot struct {
	Number   int32
	Gardener string // empty when nobody has it
	Crops    []Crop
}

// Crop is something that grows on a plot.
type Crop struct {
	Name string
	Ripe bool
}

// Handler answers GraphQL requests about g.
func Handler(g *Garden) http.Handler {
	return &relay.Handler{Schema: graphql.MustParseSchema(schema, &queryResolver{g})}
}

type queryResolver struct{ garden *Garden }

// Plot resolves the field plot of Query.
func (q *queryResolver) Plot(args struct{ Number int32 }) *plotResolver {
	for _, p := range q.garden.Plots {
		if p.Number == args.Number {
			return &plotResolver{p}
		}
	}
	return nil
}

type plotResolver struct{ plot Plot }

// Number resolves the field number of Plot.
func (p *plotResolver) Number() int32 { return p.plot.Number }
