Hints for this exercise, from far to near. Take one at a time.

## The roster changes without anyone calling Add

Follow the first test: the caller only sorted its own result. Ask what the
caller's slice and the roster's slice have in common.

## The mutex protects the call, not the slice

Names locks, reads and unlocks, so the call is safe. But what it hands out
is a view onto the roster's own array, and the caller uses it after the
lock is gone.

## Hand out a copy

Return a slice with its own backing array. The slices package has a
one-call way to make one.
