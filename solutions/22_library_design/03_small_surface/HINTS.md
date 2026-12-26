Hints for this exercise, from far to near. Take one at a time.

## Count what the package exports

The test lists every exported top-level name and compares it with what
callers need. Run `go doc -all .` to see the same list.

## Case decides what is exported

A name that starts with a capital letter is part of the API, and one that
starts with a lower-case letter is private. Make is the only name the tests
call from outside.

## Rename the helpers and the constant

Give the three helper functions and the constant lower-case names, and
update every place that uses them, including Make. Behaviour stays the same,
so the Make test keeps passing.
