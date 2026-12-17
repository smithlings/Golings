Hints for this exercise, from far to near. Take one at a time.

## Look at the call that fails to compile

One call passes a *bytes.Buffer and a *strings.Builder together. Ask what
type W would have to be for both to fit.

## One type parameter means one type per call

W is fixed once per call, so all the writers must share it. An interface
lets each value have its own type as long as it has the method.

## Broadcast only calls Write

It never needs the type back out, so a type parameter buys nothing here.
Take a slice of the interface instead and drop the brackets.
