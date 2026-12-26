Hints for this exercise, from far to near. Take one at a time.

## Let gofmt rewrite by pattern, and list before you write

The doc comment describes a mode of gofmt that rewrites syntax, not text.
Run it with the flag that only lists the files it would change, and check
that the list matches the three packages that call money.Cents.

## Wildcards carry whole expressions across

A single lower-case letter in the pattern matches any expression and
reappears on the right. The old call has the amount first and the currency
second, the new one has them the other way round.

## Write it, then clean up

Apply the rewrite with the flag that writes files, in testdata/shop only.
Then delete the old Cents function from package money, and run vet and the
tests of that module to confirm that all 36 calls became Format.
