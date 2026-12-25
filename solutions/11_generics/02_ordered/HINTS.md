Hints for this exercise, from far to near. Take one at a time.

## What does each body do with a value of T?

Go through the three bodies and look only at the values of type T. Which
ones are compared, and with which operator? Which are only passed on?

## Two sides of a constraint

There are two kinds of errors here. "Cannot compare" inside a function
means that its constraint allows too little there. "Does not satisfy" in
the test file means that the constraint shuts out a type that the test
uses.

## The weakest one that compiles

For each function, start with any and take the next one in the table only
if the body needs it. cmp.Ordered comes from the package cmp, which you
have to import.
