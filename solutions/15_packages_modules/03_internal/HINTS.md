Hints for this exercise, from far to near. Take one at a time.

## Look at who uses what

pricing.go in testdata/shop/pricing holds two things. Which one do other teams
need, and which one does only cmd/shop need? A package is imported as a whole,
so one package cannot be open for the first and closed for the second.

## Go reserves one directory name for private packages

A package under a directory called internal can only be imported by code
whose import path begins with that of the directory above it. Everything else is refused by the
go tool. Moving all of pricing there would also shut out the teams that call
Format.

## Split the package

Make a directory such as internal/discount in the shop module, and move the map
and WithDiscount into a new package there. Leave Format where it is. Then
cmd/shop/main.go imports both packages.
