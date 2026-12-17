Hints for this exercise, from far to near. Take one at a time.

## One kind of call makes every later call hang

Follow the test: after a refused withdrawal, the next Balance or Withdraw
never returns. Look at what is different on that path through Withdraw.

## The early return skips the end of the function

The unlock sits at the bottom, after the check. The branch that returns
the error leaves before reaching it, so the mutex stays held.

## Make the unlock happen on every path

Schedule the unlock right after taking the lock, the way Balance does, and
remove the explicit unlock at the bottom.
