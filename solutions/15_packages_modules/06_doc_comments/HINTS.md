Hints for this exercise, from far to near. Take one at a time.

## Run go doc -all and read what comes out

The package has no package comment, because the header in backoff.go is
cut off from the package clause by a blank line. The comments on the
functions do not start the way the tool expects either.

## Conventions for doc comments

A package comment starts with "Package" and the name, and can live in
a doc.go file with nothing else but the package clause. A comment on an
exported name starts with that name and is a complete sentence.

## Fix four comments and add a file

Create doc.go with a package comment about backoff. Then reword the
comments on Delay, Policy and the Delay method of Policy so each begins
with its own name. Policy has no comment at all yet.
