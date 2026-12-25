Hints for this exercise, from far to near. Take one at a time.

## Early returns skip the cleanup

On the failure path Backup returns before it reaches the lines that close
and unlock. Cleanup written at the end only runs on the path that gets
there, and in a panic nothing after copyFiles runs at all.

## defer runs at return, in reverse order

A deferred call runs however the function returns, and deferred calls run
last in, first out. Think about which one must be deferred first so that
close still happens before unlock, and the result comes after both.

## The result is not known at the top

A deferred call record(result) takes the value that result has on the defer
line. A deferred func() without arguments looks at result only when it runs.
Start with the bad outcome, and change it on the one path where all went well.
