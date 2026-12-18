Hints for this exercise, from far to near. Take one at a time.

## Look at which methods Duration has

Encoding already works. See what is missing for decoding.

## Decoding needs its own method

encoding/json looks for a method named UnmarshalJSON on the type. Without
one it cannot turn a JSON string into a Duration, which is a number
underneath.

## Write UnmarshalJSON on *Duration

It needs a pointer receiver, since it changes the value.
Unmarshal the data into a plain string, parse that with time.ParseDuration
(returning its error for bad text), and store the result through the
pointer.
