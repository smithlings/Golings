Hints for this exercise, from far to near. Take one at a time.

## Some methods do not match the others

Compare the receivers of Add and Union with the receivers of Has and Len. The
compiler error names T as undefined. Every method writes the type with its
parameter list, and so does every use of the type in a signature.

## Who makes the map?

A Set declared with var has a nil map. Reading from a nil map works, and
writing to it panics. Which one method writes to the map, and what could it
check first?

## Assigning a pointer copies nothing

In Union, all and s are the same Set. Start with a new empty one, and add the
values of both sets to it.
