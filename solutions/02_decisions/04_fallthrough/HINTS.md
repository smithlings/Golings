Hints for this exercise, from far to near. Take one at a time.

## Which roles contain another one?

Only the case that matches runs, so an admin gets only delete. Compare the
four lists. Which role has everything another role has, plus one more?

## Follow the chain by hand

With fallthrough the next body runs whatever its case says. Put your
finger on the case for "editor" and go down from there. Do you pass a
permission that an editor must not get?

## The one that does not fit

admin, editor and viewer form a chain. The auditor shares only read with
it. Its case can stand outside the chain and name both permissions.
