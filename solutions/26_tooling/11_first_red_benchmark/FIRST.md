# First move: take the rounding out again

A message from a colleague who works on a shop for picture frames:

> Every night a job runs the benchmark for `Quote`, the function that works out the price
> of a frame. It took 1.9 ms for as long as I can remember. Since Thursday it is about 3
> ms, and the job is red every morning, because we allow 2.5. Five commits came in on
> Thursday. One of them is mine and changes how we round. I have read it ten times and
> cannot see why it should be slow, but it must be that one. Should I take it out again,
> or can you make `Quote` faster?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Take the rounding out and wait for the job. (5 minutes, plus a night)
b. Ask Priya, who looks after the nightly job, whether anything else was new on Thursday. (2 minutes)
c. Save a CPU profile of the benchmark and look for the slowest lines. (1 hour)
d. Run the benchmark on the machine of the nightly job, ten times with Wednesday's code and ten times with today's. (15 minutes)
e. Rewrite `Quote` so that it allocates less memory. (two days)

Causes:

1. The new rounding, or another commit from Thursday, does more work.
2. A new version of Go makes slower code out of the same function.
3. Something else runs on the machine at the same time.
4. The machine has a slower processor.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: if a commit is to blame, Wednesday's code is faster in every run
Check: d

## Move 2

Expect:
Check:

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 3

## Next time
