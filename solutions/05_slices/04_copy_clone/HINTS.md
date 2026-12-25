Hints for this exercise, from far to near. Take one at a time.

## How many elements does copy move?

copy moves as many elements as the shorter of the two slices holds. How long is
the destination in Header?

## Whose array is it?

A slice expression such as log[5:] makes no new array. The garbage collector
frees an array only as a whole, and only when no slice points into it. Which
array does the result of LastLines point into?

## Let the slices package make the copy

slices.Clone returns a new slice with the same elements, in an array of its
own. Take the part that you want first, and clone only that.
