Hints for this exercise, from far to near. Take one at a time.

## Ask the go tool which lines your tests skip

Run the tests with coverage and write a profile, then open it as a page or
list it by function. Red lines in Fee are the branches TestFee never
reaches.

## Covering a line is not testing it

The grader runs your TestFee against three broken copies of Fee, and each
must fail. Read what each mutant changes in its comment, and think about
which input would tell the real Fee from that copy, including inputs exactly
at a boundary.

## One row or check per branch and per boundary

Add cases for a remote region below its own threshold, one between the two
thresholds, one at the threshold itself, and a remote order at the higher
threshold. Add a check for the empty region that looks at the error as well
as the fee.
