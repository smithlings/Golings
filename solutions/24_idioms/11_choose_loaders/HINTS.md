Hints for this exercise, from far to near. Take one at a time.

## Find the input that gets through

Run the tests and read which Weights inputs are accepted that should not
be. They are all words, not digits.

## A comparison with NaN is never true

strconv.ParseFloat parses "NaN", "Inf" and "Infinity" without an error. `w <= 0`
is false for NaN, so the range check does not stop it, and Inf is above zero.

## Ask about the value before comparing it

The math package has IsNaN and IsInf. Reject the value in Weights if either
is true, or if it is not above zero, and keep the "line N" prefix on the
error.
