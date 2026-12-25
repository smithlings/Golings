Hints for this exercise, from far to near. Take one at a time.

## Run the test and see which cases fail

Describe only knows about strings, and Flush has a problem with the buffer
case. Handle one function at a time.

## Describe needs a branch per type, and Flush needs a safe assertion

A single assertion checks only one type, and a one-value assertion panics
when it is wrong. Flush assumes every writer can flush.

## Use a type switch and the comma-ok form

In Describe, switch on the value's type with a case for each listed type,
nil, and a default that prints the type with %T. A case with two types leaves you
an any: strconv.Itoa refuses it, and the functions in fmt take it. In Flush, assert with
comma-ok and return nil when it fails.
