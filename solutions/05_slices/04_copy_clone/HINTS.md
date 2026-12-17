Hints for this exercise, from far to near. Take one at a time.

## How many elements does copy move?

copy moves as many elements as the shorter of the two slices holds. Check
the length of the destination here.

## A nil destination has length 0

out is nil, so nothing is copied and the function returns an empty slice.
Sub-slicing the packet would not help either, since that shares the array.

## Let the slices package make the copy

The slices package has a function that returns a new slice with the same
elements. Apply it to the first four bytes and return the result.
