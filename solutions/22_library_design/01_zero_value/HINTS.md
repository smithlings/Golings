Hints for this exercise, from far to near. Take one at a time.

## Ask what NewMeter gives you

NewMeter sets two fields. For a caller who writes `var m Meter`, both are zero.
Run the tests and see what each of the two zeros does in Add.

## A nil map can be read but not written

Reading a missing key from a nil map works, and so does len. Only the line that
writes needs a map. Let Add create it there when it is nil. Nobody has to call
make first.

## Zero can stand for the default

Add can use 100 when MaxRoutes is 0. Then look at the order of its checks: when
the Meter is full, which routes should still reach the map?
