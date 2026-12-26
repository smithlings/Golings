Hints for this exercise, from far to near. Take one at a time.

## Begin with the schema

Write the three new fields into type Plot, and a new type Crop below it. The text of the
panic then tells you which method is missing or has the wrong type.

## Where the ! belongs

gardener and moisture can be null, so they have none. crops is never null and has no nulls
in it: `[Crop!]!`. Its argument can be left out, so that has no ! either:
`crops(ripe: Boolean)`.

## Null is a nil pointer

A field without ! has a pointer as its Go type. Gardener returns *string, and nil for an
empty name. Crops takes `args struct{ Ripe *bool }`, and args.Ripe is nil when the client
did not say it. A nil slice is fine for a list: the library answers `[]`.

## The sensor belongs in the resolver

Moisture takes a ctx and returns (*float64, error). It asks the Sensor itself, so nobody
waits who did not ask for the field. For that, plotResolver needs the Sensor: give it a
second field, and fill it in Plot of queryResolver. When the sensor fails, return nil and
the error. A crop needs a resolver type of its own, with Name and Ripe.
