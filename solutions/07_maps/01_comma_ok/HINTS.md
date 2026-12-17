Hints for this exercise, from far to near. Take one at a time.

## Look at what PortFor does for an unknown service

It never returns an error. Work out what the map hands back for a name
that is not in it.

## A missing key and a stored zero look the same

Indexing a map with a missing key gives the zero value, here 0, with no
sign that anything was missing. A plain index cannot tell a registered
port of 0 from no entry.

## Ask the map for a second value

Receive both the value and a bool from the lookup. When the bool is false,
return an error that includes the service name.
