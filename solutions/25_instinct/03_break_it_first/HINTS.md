Hints for this exercise, from far to near. Take one at a time.

## Think of prices people really type

The shipped tests only cover plain cases. Read ParseCents and ask, for each
step it takes, what a person could type that it would accept but mean
something else, or reject when it should not.

## Look at the two halves and the dot

Each half goes through Atoi, which accepts more than digits. The cents half
is added as a whole number, whatever its length. The sign is read from the
whole part only. Pick inputs that exercise these.

## A row is an input and the cents it should give

Add rows to breaking_test.go until the original fails on each. Then change
ParseCents: take the sign off first and apply it to the total, accept one or
two digits after the dot (one means tenths), accept only digits there, and
reject an empty fraction.
