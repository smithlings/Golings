Hints for this exercise, from far to near. The first two are for stage 1, the last two for stage 2.

## Stage 1: small types inside bigger ones
TypeOf returns text, so print some results and read them as Go. For the items of
an array and for each property of an object, TypeOf can call itself and put the
result into its own text. Pass an error on from there. What is left at the end
of the function is an error as well.

## Stage 1: one field of a struct
A line has three parts: the name in Go, the type, and a tag with the name in
JSON. Go through the names in sorted order, because a map has none. An int
cannot say "missing", and nil can. So the type of a property that is not
required gets a * in front, and its tag gets ,omitempty, which leaves out a nil
pointer and keeps a pointer to 0.

## Stage 2: a file is text around the types
Decode the document into a struct that has only components and schemas, the last
one as a map from a name to a *jsonschema.Schema. Write the comment, the package
line and one type for each name, in sorted order. format.Source in go/format
does the rest.

## Stage 2: where a $ref stands
Look at Schema.Ref before Schema.Type. It has to begin with
#/components/schemas/, and what stands after that is the name. strings.CutPrefix
tells you both. Whether the name exists, only the map of all schemas can tell,
so the function that writes types needs that map. TypeOf keeps its form and
calls that function without any schemas.
