// Wrong: the sensor is read for every plot, also when nobody asks for the moisture.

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
			m, err := q.garden.Sensor(context.Background(), p.Number)
			return &plotResolver{p, func(context.Context, int32) (float64, error) { return m, err }}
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
