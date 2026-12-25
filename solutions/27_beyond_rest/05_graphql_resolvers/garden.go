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
		# The name of the gardener, or null when the plot is free.
		gardener: String
		# From 0, dry, to 1. It is null when the sensor gives no answer.
		moisture: Float
		# All crops, or only those that are ripe or not ripe.
		crops(ripe: Boolean): [Crop!]!
	}

	type Crop {
		name: String!
		ripe: Boolean!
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
			return &plotResolver{p, q.garden.Sensor}
		}
	}
	return nil
}

type plotResolver struct {
	plot   Plot
	sensor func(ctx context.Context, number int32) (float64, error)
}

// Number resolves the field number of Plot.
func (p *plotResolver) Number() int32 { return p.plot.Number }

// Gardener resolves the field gardener of Plot.
func (p *plotResolver) Gardener() *string {
	if p.plot.Gardener == "" {
		return nil
	}
	return &p.plot.Gardener
}

// Moisture resolves the field moisture of Plot.
func (p *plotResolver) Moisture(ctx context.Context) (*float64, error) {
	m, err := p.sensor(ctx, p.plot.Number)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Crops resolves the field crops of Plot.
func (p *plotResolver) Crops(args struct{ Ripe *bool }) []*cropResolver {
	crops := []*cropResolver{}
	for _, c := range p.plot.Crops {
		if args.Ripe == nil || *args.Ripe == c.Ripe {
			crops = append(crops, &cropResolver{c})
		}
	}
	return crops
}

type cropResolver struct{ crop Crop }

// Name resolves the field name of Crop.
func (c *cropResolver) Name() string { return c.crop.Name }

// Ripe resolves the field ripe of Crop.
func (c *cropResolver) Ripe() bool { return c.crop.Ripe }
