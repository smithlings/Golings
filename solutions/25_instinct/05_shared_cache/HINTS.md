Hints for this exercise, from far to near. Take one at a time.

## The order of calls matters, so something is being modified

Each part passes its own test, and the combined test fails only after the
page was rendered. Find what Header does to the slice it is given, and where
that slice came from.

## A slice from the cache is the cache's memory

Get hands out the very slice it stores, so a caller that sorts or edits it
changes the cache for everyone. Decide who owns that memory and who may
write to it.

## Protect it where every caller benefits

Having Get return a copy makes the cache safe for all current and future
callers. The slice load returned has the same problem from the other side: the
cache does not own it either. You can also make Header work on its own copy, as defence at the
other end. The unit tests of both parts must keep passing, including the hit
counts.
