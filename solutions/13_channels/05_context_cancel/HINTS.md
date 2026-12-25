Hints for this exercise, from far to near. Take one at a time.

## Poll ignores ctx

Nothing in the loop looks at the context, and time.Sleep cannot be
interrupted. A cancelled caller still waits for the next ready call.

## Wait on a channel instead of sleeping

time.NewTicker(d) returns a ticker, and its field C is a channel that receives
once per interval. Select on it together with ctx.Done(), so the wait ends early
when the context is done.

## Create the ticker once, outside the loop

Stop it with defer. In the loop, keep the ready check first, then select:
on ctx.Done return ctx.Err(), on the ticker just go round again.
