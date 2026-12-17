Hints for this exercise, from far to near. Take one at a time.

## Compile first and read the errors

Even before the layout, there are two bugs: store calls its own method by
a name that cannot be reached from another package, and the store panics
when used. Fix the layout and these as you go.

## Match each file to its place

The two mains each go in their own directory under cmd. utils holds an
encoder and a URL check: the encoder gets its own package, and the check
is only used by the store. Everything lives under internal.

## Move, then repair

Move store to internal/store and Encode to internal/code, and update the
imports in both commands and in the store. Export the method the CLI
calls, keep the URL check unexported inside the store, and make the links
map in New before anything writes to it.
