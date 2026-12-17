Hints for this exercise, from far to near. Take one at a time.

## Look at what ReadLimit does with its errors

Count the calls that can fail, and what happens to the error each one
returns.

## An underscore throws the error away

Both errors are discarded, so a missing file or text that is not a number
carries on with an empty value. The function then returns nil as if it
had worked.

## Check each error right after its call

Keep each error in a variable and, if it is not nil, return 0 and that
error at once. Only the number goes back on the success path.
