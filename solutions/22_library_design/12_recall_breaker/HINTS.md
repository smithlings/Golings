Hints for this exercise, from far to near. Take one at a time.

## The breaker never opens, however many failures you record

Even "xxx" with a limit of 3 leaves Allow returning true. Follow the failure
count: who increments it, and does the Breaker that Allow reads see the
change?

## Check what each method receives

A method gets its receiver the same way a function gets an argument. Look at
the receivers of Allow and Record and ask what Record changes.

## Make the methods work on the caller's Breaker

Record is changing a copy that is thrown away at the end of the call. Give
both methods a receiver that points at the Breaker, so they share one value,
and New already returns a pointer.
