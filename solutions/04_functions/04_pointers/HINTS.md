Hints for this exercise, from far to near. Take one at a time.

## Who owns the value

Both functions change something, but not the caller's variable. For
Deposit, look at the parameter type: the function receives its own copy.
For Reset, look at what the assignment changes.

## Copies and addresses

Deposit adds to a copy of the account, which is thrown away. Reset points
its local pointer at a new int, which also leaves the caller's int alone.

## Write through the pointer

Make Deposit take a pointer to Account. Callers then pass &acct and the
field access stays the same. In Reset, assign to what the pointer points
at, not to the pointer.
