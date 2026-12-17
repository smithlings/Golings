Hints for this exercise, from far to near. Take one at a time.

## What happens on the early break?
The titles come out right. The test also checks that no connection is still
in use afterwards, so look at the ways out of the function.

## Open rows hold a connection
Reading all rows closes them, but a break or a return in the loop does not.
Until Close is called, the connection stays in use.

## Defer the close right after the error check
Add defer rows.Close() after the query succeeds. Then, after the loop, check
rows.Err() rather than returning nil, because Next also stops on an error.
