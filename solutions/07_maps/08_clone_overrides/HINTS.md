Hints for this exercise, from far to near. Take one at a time.

## Look at what WithOverrides writes to

Call it twice with different overrides, as the test does, and follow
which map each call changes.

## A map argument is not copied

The function receives the same map the caller has, so writing to defaults
writes to the caller's data. Returning it does not make a new one.

## Work on a copy

Make a copy of defaults first, apply the overrides to that copy, and
return it. The maps package has a function for each of those two steps.
