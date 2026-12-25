Hints for this exercise, from far to near. Take one at a time.

## Two places for one rule
Compare the 6 in openapi.go with the 4 in routes.go. Correcting the number helps
until the next change. The text has to go, and the document has to be made in
Handler, where the list is known.

## One entry at a time
Write a function that takes one Route and returns what stands under "post" in
the typed document. You can use structs with json tags, or maps with any as the
value. A schema goes in as it is. What only some routes have must be missing for
the others, not null and not empty.

## Names in the path
strings.Split at the slashes gives the parts of a path. A part that starts with
a brace is a name, and gives one parameter.

## Put the entries together
Two routes can have the same path, so paths is a map of maps. Make the inner map
only if there is none for this path yet, then set the entry under the method in
small letters. Start with a map that is made and empty: a nil map is printed as
null.
