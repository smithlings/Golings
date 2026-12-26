Hints for this exercise, from far to near. Take one at a time.

## Look at what WithOverrides writes to

Call it twice with different overrides, as the test does, and follow
which map each call changes.

## A map argument is not copied

The function receives the same map the caller has, so writing to defaults
writes to the caller's data. Returning it does not make a new one.

## Work on a copy

Start from a new map that belongs to the function, write the defaults into it
and then the overrides, and return it. maps.Copy does each step. maps.Clone
looks shorter, but the clone of a nil map is nil, and nil cannot be written to.
