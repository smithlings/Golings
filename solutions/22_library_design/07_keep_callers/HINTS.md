Hints for this exercise, from far to near. Take one at a time.

## Read the build error of blog, then look at feed

The test prints the compiler output for whichever caller fails. Compare how
blog calls slug.Make with how Make is declared in testdata/slug.

## Callers keep the old signature, new needs get a new name

blog stores Make in a variable of a fixed function type, so Make cannot
change shape at all. feed calls a function named MakeMax that takes a title
and a limit.

## Restore Make and add MakeMax beside it

Edit testdata/slug/slug.go only. Make goes back to taking just a title, and
a new MakeMax takes the title and the limit. Make can simply call MakeMax
with a limit that means no limit.
