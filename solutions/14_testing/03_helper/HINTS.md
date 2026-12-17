Hints for this exercise, from far to near. Take one at a time.

## Run the mutant build and read the line numbers

The failures are reported at one fixed line, however many calls there
are. Check whether that line helps you find the call that failed.

## The testing package can skip a function when reporting

Calling a method on t at the start of a function marks it as a helper.
Failures are then attributed to the nearest caller that is not marked.

## One call at the top of assertTemp

Add the t method for it as the first statement of assertTemp. Keep the
calls in TestParseCelsius as they are.
