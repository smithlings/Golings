Hints for this exercise, from far to near. Take one at a time.

## Follow one bad night

The worker mail fails after 2 seconds, and RunAll stops the others. What does
api return then, and which of the two errors comes first in the slice? Also
look at the context that Release gets, and what has happened to it by then.

## Let the context remember the reason

The time limit puts its reason into the context at the moment it stops the work.
The worker that fails first can do the same with its error. Nobody has to pick one
error out of a list afterwards, because a context keeps only the first cause.

## Read it at the right moment

Take context.Cause after all workers have returned, and before you cancel
anything yourself to clean up. It is nil when nothing has stopped them. Each
Release needs a context that is made from the caller's, does not end with it, and
has a time limit of its own.
