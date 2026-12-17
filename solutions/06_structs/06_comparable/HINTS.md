Hints for this exercise, from far to near. Take one at a time.

## Read the compile error

It points at the comparison in Equal and says which type is the
problem. Look at the types of the fields in Route.

## One field is not comparable

A slice cannot be compared with ==, and one such field makes the whole
struct incomparable. So the comparison of two Routes does not compile.

## Compare field by field

Combine one comparison per field. For the two strings == is fine, and for
Stops use the slices package's function that compares two slices element
by element.
