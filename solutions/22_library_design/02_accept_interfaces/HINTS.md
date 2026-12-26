Hints for this exercise, from far to near. Take one at a time.

## Look at what Load asks for, and what it hands back

The first test passes a string reader and then calls Len on the result.
Check both the parameter type and the result type of Load.

## Load only reads from its argument

A file is one way to read bytes, but the function never uses anything beyond
reading. The standard library has a small interface for exactly that.

## Take the small interface, return the real type

Change the parameter to the reader interface from io and return *PriceList.
Once Load returns the concrete type, the Catalog interface has no user left
and can go.
