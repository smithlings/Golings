Hints for this exercise, from far to near. Take one at a time.

## Look at where routes is set up

Follow the zero Registry from `var r Registry` through the methods. See
what ever gives the routes field a value.

## Operations on a nil map are not all alike

Some operations work on a nil map and one of them does not. Compare what
Handler does with routes to what Register does.

## Create the map on first write

At the top of Register, check whether routes is nil and make it if
so. Handler can stay as it is.
