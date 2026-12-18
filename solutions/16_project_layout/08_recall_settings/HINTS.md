Hints for this exercise, from far to near. Take one at a time.

## The defaults are not constant

Call For("staging") and then For("dev") by hand. dev should get the
defaults, and it gets staging's values. Something is shared between calls.

## Assigning a map does not copy it

cfg := defaults gives two names for one map. Writing through cfg writes
the package-level defaults, and every later call starts from that.

## Start from a copy

Build the result in a new map that holds the defaults' entries, then apply
the overrides to it. The maps package can make that copy in one call.
