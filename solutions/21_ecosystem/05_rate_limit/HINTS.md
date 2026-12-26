Hints for this exercise, from far to near. Take one at a time.

## Everything goes out at once
Notify sends all the messages immediately, and the limiter is never created.
See what the test expects about timing.

## A token bucket makes you wait
rate.NewLimiter takes a rate in events per second and a burst size. Wait
blocks until a token is free, or returns an error if the context ends or its
deadline cannot be met.

## Build the limiter, wait before each send
In NewNotifier create the limiter from perSecond (rate.Every turns an interval into a rate) and burst. In Notify call
the limiter's Wait with ctx before each send, and return its error, wrapped
with some context, without sending that message.
