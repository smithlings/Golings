Hints for this exercise, from far to near. Take one at a time.

## Run never looks at ctx
As written, Run serves forever and only returns when serving fails. The test
cancels ctx and waits for it to return.

## Serve blocks, so wait for two things
Start Serve in a goroutine and wait for either ctx to end or Serve to return.
After ctx ends, call Shutdown with its own context that has 10 seconds, made
from context.WithoutCancel(ctx), because ctx is already cancelled. Serve then
returns http.ErrServerClosed.

## Treat ErrServerClosed as success
Send Serve's error out of the goroutine on a channel. After Shutdown
succeeds, receive from it and return nil if it is http.ErrServerClosed, and
the error otherwise. If Serve fails on its own first, return that error.
