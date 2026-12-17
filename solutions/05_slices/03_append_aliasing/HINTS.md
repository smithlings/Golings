Hints for this exercise, from far to near. Take one at a time.

## Who else sees the array?

append writes into the existing array when the slice has room left. The
caller's slice may share that array with the result.

## Spare capacity is the problem

If base has capacity beyond its length, the new element lands in that
spare room, and two calls on the same base write into the same place.

## Force a copy

The header shows a way to remove the spare capacity from a slice. Do that
to base inside WithArg before appending, so append has to allocate a new
array. You will need an import.
