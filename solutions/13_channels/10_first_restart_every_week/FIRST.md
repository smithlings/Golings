# First move: restart it every Monday

A message from the team that runs the shop's price service:

> The price service needs more memory every day. On Monday it uses 80 MB, by
> Friday 2 GB, and on Saturday the kernel kills it. We restart it every Monday now.
> The number of requests is the same each day, and nothing in the logs looks like
> an error. For each request it asks three suppliers for a price and answers with
> the first price that arrives. Could you find out why?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Compare two graphs you already have, goroutine count and memory, over the week. (1 minute)
b. Read the last week of logs for errors. (1 hour)
c. Give the service 8 GB and see whether it lasts longer. (two and a half weeks)
d. Save a goroutine profile twice, an hour apart, and compare the largest groups. (5 minutes, plus the hour)
e. Read through all the code that handles a request. (half a day)

Causes:

1. A cache of prices without a size limit.
2. Goroutines that wait forever to send a price nobody receives.
3. Calls to a supplier that never answer and have no timeout.
4. The garbage collector does not run often enough.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: the number of goroutines climbs with the memory
Check: a

## Move 2

Expect: most of them are parked in the same line
Check: d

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

Cause: 2

## Next time
