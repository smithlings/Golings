Hints for this exercise, from far to near. Take one at a time.

## Read the compiler errors

There is one error per unused thing, with a line number. Some point at an
import, some at local variables.

## Remove or discard

A variable you never read is either not needed at all, or it is a result
you must receive because the function returns it. Delete the first kind.
For the second kind, the blank identifier takes the place of a name.

## Fix imports too

An import nothing uses is an error as well. Drop it from the list, and
if only one import is left you can write it on a single line.
