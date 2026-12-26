Hints for this exercise, from far to near. Take one at a time.

## Order of the conditions

The panic comes from the first operand, which reads a field through a
pointer that may be nil. The nil checks are further right, so they never
get the chance.

## && stops at the first false

If the left side is false, the right side is never evaluated. So a check
placed on the left protects everything to its right.

## Guard outermost first

Write the checks in the order of the pointers: Config, then its TLS field,
then the CertFile comparison last.
