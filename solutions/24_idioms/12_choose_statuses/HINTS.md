Hints for this exercise, from far to near. Take one at a time.

## Run the tests and read the first failure

One status prints wrong. Compare the String switch with the constants above
it, one by one.

## A switch can leave a value out without complaint

If no case matches, a switch runs the default, and the compiler does not
say a constant was skipped. Here the default is "unknown", so a status that
has no case looks like a status that does not exist.

## Add the missing case

String needs a case for every constant, each returning its lower-case name.
CanCancel is already right, and the "unknown" default must stay for values
that are not a status.
