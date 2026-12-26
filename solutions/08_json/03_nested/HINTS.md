Hints for this exercise, from far to near. Take one at a time.

## Look at the Order struct

The test reads Customer and Items from an Order, and the Customer and
Item types already exist. Check what Order itself holds.

## The Go types mirror the JSON

Keys the struct has no field for are ignored without an error. An object
nests as a struct field and an array becomes a slice, each with a tag
giving its key.

## Add two fields, then write TotalCents

Add a Customer field and an Items field (a slice of Item) with tags for
"customer" and "items". TotalCents then loops over Items, adding quantity
times price for each.
