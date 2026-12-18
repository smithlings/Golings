Hints for this exercise, from far to near. Take one at a time.

## Start with who imports catalog directly

From inside testdata/shop, `go list` can print the import list of every
package. Find the packages that name catalog, and add catalog itself to the
answer.

## The effect travels through other packages

A package that imports one of those packages is affected too, and so on down
the chain. Also check imports that appear only in test files, which go list
shows in the TestImports and XTestImports fields, and imports written with a blank identifier for
their side effects.

## Grow the set until nothing new joins it

Repeat the search with each newly found package, and stop when a pass adds
nothing. Write the full import paths, one per line, sorted, with catalog
included. Packages that do not depend on catalog in any of these ways stay
out.
