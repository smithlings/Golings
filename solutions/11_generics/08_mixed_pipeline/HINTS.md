Hints for this exercise, from far to near. Take one at a time.

## Two functions are stubs

Filter hands back its input untouched and GroupBy returns nil. The test
chains them, so start with whichever failure message you see first.

## Filter returns a function, it does not loop

Filter must return a new iterator: a function that takes yield and ranges
over the input itself. Nothing may run until someone ranges over the
result, and it has to stop when yield says stop.

## GroupBy is the eager one

Make a map from K to a slice of V, range over the sequence, and append
each value under key(v). For Filter, call yield only for values keep
accepts, and return when yield returns false.
