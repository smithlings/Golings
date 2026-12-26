Hints for this exercise, from far to near. Take one at a time.

## Count where the failure is reported

Run the test and see how many places log the same bad row. Then check
who is meant to log.

## Lower layers return errors, only Run logs

parseRow and Import both log and also return the error, so the same
problem shows up in several places. The line number is also missing,
because Import has no context to add.

## Remove the two logs and add the line number

Delete the Log calls in parseRow and Import. In Import, wrap the error with
the position of the line (counting from 1) using %w. Run already logs once.
