Hints for this exercise, from far to near. Take one at a time.

## Who else sees the array?

append writes into the existing array when the slice has room left. The
caller's slice may share that array with the result.

## Spare capacity is the problem

If base has capacity beyond its length, the new element lands in that
spare room, and two calls on the same base write into the same place.

## Force a copy

Give append a slice with no spare capacity, or a copy of base, so it has
to allocate a new array. slices.Clip and slices.Clone are the two functions for that, and
the full slice expression s[low:high:max] limits the capacity too.
