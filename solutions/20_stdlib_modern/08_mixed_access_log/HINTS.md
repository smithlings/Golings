Hints for this exercise, from far to near. Take one at a time.

## One failing test at a time

Each test points at a different part of the loop. Compare the log entries
first: what does a time.Duration look like as a JSON number?

## Follow three special lines through the loop

Take a blank line, and watch n. Take a request of exactly one second. Take a
duration that does not parse, and look at which error is wrapped. The status
a few lines above does the same job.

## Why did the loop end?

Scan returns false at the end of the input, and also when reading fails. Only
one method of the Scanner can tell you which it was, and it has to be asked
after the loop. When reading fails in the middle of a line, the half line does
not parse either, so ask the same question before you call a line malformed.
