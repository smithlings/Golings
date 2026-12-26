Hints for this exercise, from far to near. Take one at a time.

## The test spends real seconds in two sleeps

Each time.Sleep waits on the real clock, so the whole test takes three
seconds. The store itself needs no change.

## A bubble gives its goroutines a fake clock

Inside testing/synctest, sleeping, timers and time.Now move forward on
their own when everything in the bubble is blocked. So elapsed time is
still measured correctly, only instantly.

## Wrap the body of the test

Call synctest.Test with t and a function taking its own t, and put the
store creation, the sleeps and both checks inside that function. Use the
inner t for the error calls.
