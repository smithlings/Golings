Hints for this exercise, from far to near. Take one at a time.

## The mux has one catch-all route
Everything under /courses/ goes to one handler that never looks at the method
or the shape of the path. The patterns in the header can do that work.

## Patterns carry method and wildcards
A pattern can start with a method and contain {name} segments, which you read
with r.PathValue. A path registered only for GET makes the mux itself answer
405 for other methods, and it answers 404 for paths that match nothing.

## Register two GET patterns
Register one pattern for /courses/{id} and one for the lesson path with {id}
and {n}, each starting with GET. Drop the TrimPrefix and read the values with
PathValue.
