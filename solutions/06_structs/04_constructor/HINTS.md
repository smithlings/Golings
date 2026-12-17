Hints for this exercise, from far to near. Take one at a time.

## Look at what NewAccount returns

It always returns a nil error, whatever it is given. The second test case
shows which inputs should have failed.

## Validate before building

A constructor is the one place that can refuse bad input, because the
fields are unexported and nobody else can set them. Check the arguments
first and return early when one is wrong.

## Return nil and an error for each bad input

Check the owner for emptiness and the limit for being negative, each with
its own error. Only when both pass, return the account and a nil error.
