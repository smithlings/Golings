Hints for this exercise, from far to near. Take one at a time.

## Look at what Evict does now

It touches nothing and returns 0. It has two jobs: remove the expired
entries, and report how many went.

## An entry is expired when it is older than ttl

For each entry, the time since it was last seen is now minus that time. It
is expired when that gap is longer than ttl.

## Count by comparing lengths

Note len before you delete, remove the expired entries (the maps package
can do it in one call with a test per entry), and return the difference
from the new len.
