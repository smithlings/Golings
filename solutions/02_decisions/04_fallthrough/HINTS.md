Hints for this exercise, from far to near. Take one at a time.

## Cases are exclusive

Only the case that matches runs, so an admin gets only delete. You want
each role to also get everything the roles below it get.

## Carry on into the next case

The last statement of a case can be fallthrough, which runs the next
case's body without checking its condition. Look at the order of the cases:
it already goes from most to fewest permissions.

## Where to add it

Add it at the end of the admin case and at the end of the editor case. The
viewer case is last and does not need it.
