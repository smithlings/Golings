Hints for this exercise, from far to near. Take one at a time.

## Run the tests and read the panic message

The panic comes from the first write to a Meter you never set up. Ask what a
`var m Meter` holds in its map field.

## A nil map can be read but not written

Reading a missing key from a nil map works, so Count is fine. Add is the
method that has to deal with the map not existing yet.

## Make the map where it is first needed

Let Add check whether the map is nil and create it then. With that in place
nobody needs NewMeter, and the last test wants it gone.
