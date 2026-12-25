Hints for this exercise, from far to near. Take one at a time.

## Who is meant to import this code?

This is a billing service, not a library. Go through its three packages and
write down for each one who needs it: billing alone, or somebody else as well?

## The go tool can enforce who imports

A package below an internal directory can be imported only by code whose import
path begins with that of the directory above it. Moving there turns a wish into a
rule. A package that another team builds on must stay outside, and then every
change to it is a change for them.

## Move the packages and fix the imports

Make internal at the module root and move config and invoices into it. The
messages in events are what accounting needs, so that package goes to the root
of the module. Delete pkg, and change the imports in main.go, in invoices and in
accounting.
