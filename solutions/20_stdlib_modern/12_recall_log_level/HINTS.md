Hints for this exercise, from far to near. Take one at a time.

## Try an unknown name
The four good names work. Ask what NewLogger does for a name that is not in
the list, and for an empty one.

## A missing key still gives a value
Looking up a key that is not in the map does not fail, it gives the zero
value, which here is a real level. So nothing tells you the name was unknown.

## Use the second result of the lookup
Take the ok value from the map lookup. When it is false return an error that
includes the name, and a nil logger. Otherwise build the handler as before.
