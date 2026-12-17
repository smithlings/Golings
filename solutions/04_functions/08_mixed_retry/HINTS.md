Hints for this exercise, from far to near. Take one at a time.

## Start with the edge case

Deal with attempts below one first: return the sentinel error and do not
call op at all.

## Loop and remember the last error

Call op up to attempts times and stop at the first nil. Keep the error from
the most recent call outside the loop so you can use it after the loop
ends.

## Wrap it

When every call failed, build the message with fmt.Errorf, put the count
in it, and use %w for the last error so errors.Is still finds it.
