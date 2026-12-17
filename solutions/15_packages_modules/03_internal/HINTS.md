Hints for this exercise, from far to near. Take one at a time.

## Work inside testdata/shop

The pricing package sits at the root of the module, so any other module
can import it. The tests also want it gone from there.

## Go reserves one directory name for private packages

A package under a directory called internal can only be imported from
code rooted at the directory above it. Everything else is refused by the
go tool.

## Move the directory and fix the import

Make an internal directory in the shop module and move pricing into it.
Then change the import path in cmd/shop/main.go to include internal, and
run it again.
