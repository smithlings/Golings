Hints for this exercise, from far to near. Take one at a time.

## The upload can fail without the caller knowing
Everything in the data path looks fine. Think about which failure the
function never reports.

## Some errors only appear at the end
The destination sends its buffered data when it is closed, so Close can fail
even when every write worked. The deferred call throws that error away.

## Use a named return and combine the errors
Name the result error and replace the first defer with one that sets it from
the result of w.Close, joined with any error already there (errors.Join).
Success then returns nil only if the close succeeded too.
