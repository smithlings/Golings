Hints for this exercise, from far to near. Take one at a time.

## Handle the cheap answers first

The method check stands alone: anything other than the three allowed
methods answers 405 whatever the path is. Do it before looking at the path.

## Two kinds of path

"/health" is an exact match. "/users/<id>" has a prefix you can strip with
strings.CutPrefix, and that also tells you whether the prefix was there.

## Check the id

What is left after the prefix has to be a number between 1 and 100. Convert
it, and require that there was no error and that it is in range. Anything
else, including every other path, falls through to 404.

strconv.Atoi also accepts a sign, as in "+5". strconv.ParseUint does not.
