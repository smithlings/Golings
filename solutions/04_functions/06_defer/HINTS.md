Hints for this exercise, from far to near. Take one at a time.

## Early returns skip the cleanup

On the failure path Backup returns before it reaches the lines that close
and unlock. Cleanup written at the end only runs on the path that gets
there.

## defer runs at return, in reverse order

A deferred call runs however the function returns, and deferred calls run
last in, first out. Think about which one must be deferred first so that
close still happens before unlock.

## Defer right after each step

Defer the unlock where the lock is taken, and the close where the file is
opened, and remove the plain calls at the end. Do not defer the copy
step.
