Hints for this exercise, from far to near. Take one at a time.

## Look at what Duplicate returns

It sets the number and returns the struct it was given. Think about what
the Lines field of that struct points at.

## A slice field is a header, not the elements

Copying an Invoice copies the Lines header: pointer, length and
capacity. Whatever the pointer leads to is not duplicated by the assignment.

## Give the duplicate its own slice

Before returning, replace the duplicate's Lines with a fresh copy of the
same elements. The standard library's slices package has a function for
exactly that.
