Hints for this exercise, from far to near. Take one at a time.

## Each failed job appears twice in the log

Run the test and count the log lines for one failure. The error returned
is correct, so the problem is in what happens around it.

## Follow one failure from process to Run

process logs the failure and returns it. Run then receives that error and
logs it too. Look for where an error is both reported and passed on.

## Pick one place to handle it

Keep the return, which Run already collects and joins, and remove the log
call from process. Run keeps the single log line for each failed job.
